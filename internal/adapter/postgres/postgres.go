package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgconn/ctxwatch"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
)

func init() {
	db.Register(connstr.DriverPostgres, Open)
	db.RegisterClassifier(classify)
}

type conn struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, cfg connstr.ConnConfig) (db.Conn, error) {
	dsn, err := cfg.DSN()
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}
	cfgPool, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}
	// By default pgx drops the connection on cancel and the server keeps running the query.
	cfgPool.ConnConfig.BuildContextWatcherHandler = func(c *pgconn.PgConn) ctxwatch.Handler {
		return &pgconn.CancelRequestContextWatcherHandler{Conn: c, DeadlineDelay: 5 * time.Second}
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfgPool)
	if err != nil {
		return nil, fmt.Errorf("postgres: open: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres: ping: %w", err)
	}
	return &conn{pool: pool}, nil
}

func (c *conn) Dialect() db.Dialect { return db.DialectPostgres }

func (c *conn) Ping(ctx context.Context) error { return c.pool.Ping(ctx) }

func (c *conn) Close() error {
	c.pool.Close()
	return nil
}

func (c *conn) Begin(ctx context.Context) (db.Tx, error) {
	t, err := c.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	return tx{tx: t}, nil
}

type tx struct {
	tx pgx.Tx
}

func (t tx) Exec(ctx context.Context, sql string, args ...any) (int64, error) {
	tag, err := t.tx.Exec(ctx, sql, args...)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (t tx) Commit(ctx context.Context) error { return t.tx.Commit(ctx) }

func (t tx) Rollback(ctx context.Context) error { return t.tx.Rollback(ctx) }

func (c *conn) Query(ctx context.Context, sql string, args ...any) (db.Rows, error) {
	return query(ctx, c.pool, sql, args...)
}

type queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func query(ctx context.Context, q queryer, sql string, args ...any) (db.Rows, error) {
	r, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	typeMap := r.Conn().TypeMap()
	var cols []db.Column
	for _, fd := range r.FieldDescriptions() {
		typ := fmt.Sprintf("oid:%d", fd.DataTypeOID)
		if t, ok := typeMap.TypeForOID(fd.DataTypeOID); ok {
			typ = t.Name
		}
		cols = append(cols, db.Column{Name: fd.Name, Type: typ, Nullable: true})
	}
	return &rows{rows: r, columns: cols}, nil
}

type rows struct {
	rows    pgx.Rows
	columns []db.Column
}

func (r *rows) Columns() []db.Column { return r.columns }

func (r *rows) Next() bool { return r.rows.Next() }

func (r *rows) Values() ([]any, error) { return r.rows.Values() }

func (r *rows) Err() error { return r.rows.Err() }

func (r *rows) Close() error {
	r.rows.Close()
	return r.rows.Err()
}

func (c *conn) Schemas(ctx context.Context) ([]string, error) {
	const q = `SELECT nspname FROM pg_namespace
		WHERE nspname NOT LIKE 'pg\_%' AND nspname <> 'information_schema'
		ORDER BY nspname`
	return collect(ctx, c.pool, q, func(r pgx.Rows) (string, error) {
		var s string
		return s, r.Scan(&s)
	})
}

func (c *conn) Tables(ctx context.Context, schema string) ([]db.Table, error) {
	const q = `SELECT c.relname FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = $1 AND c.relkind IN ('r', 'p')
		ORDER BY c.relname`
	return collect(ctx, c.pool, q, func(r pgx.Rows) (db.Table, error) {
		t := db.Table{Schema: schema}
		return t, r.Scan(&t.Name)
	}, schema)
}

func (c *conn) Columns(ctx context.Context, schema, table string) ([]db.Column, error) {
	const q = `SELECT a.attname,
			format_type(a.atttypid, a.atttypmod),
			NOT a.attnotnull AND NOT pk.is_pk,
			pg_get_expr(d.adbin, d.adrelid),
			pk.is_pk,
			EXISTS (
				SELECT 1 FROM information_schema.columns ic
				WHERE ic.table_schema = $1 AND ic.table_name = $2
					AND ic.column_name = a.attname AND ic.is_generated = 'ALWAYS'
			)
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
		CROSS JOIN LATERAL (
			SELECT EXISTS (
				SELECT 1 FROM pg_index i
				WHERE i.indrelid = a.attrelid AND i.indisprimary AND a.attnum = ANY (i.indkey)
			) AS is_pk
		) pk
		WHERE n.nspname = $1 AND c.relname = $2 AND a.attnum > 0 AND NOT a.attisdropped
		ORDER BY a.attnum`
	return collect(ctx, c.pool, q, func(r pgx.Rows) (db.Column, error) {
		var col db.Column
		return col, r.Scan(&col.Name, &col.Type, &col.Nullable, &col.Default, &col.IsPK, &col.Generated)
	}, schema, table)
}

func (c *conn) ColumnNames(ctx context.Context) (db.SchemaColumns, error) {
	const q = `SELECT n.nspname, c.relname, a.attname
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relkind IN ('r', 'p', 'v', 'm', 'f') AND a.attnum > 0 AND NOT a.attisdropped
			AND n.nspname NOT LIKE 'pg\_%' AND n.nspname <> 'information_schema'
		ORDER BY n.nspname, c.relname, a.attnum`
	names, err := collect(ctx, c.pool, q, func(r pgx.Rows) ([3]string, error) {
		var n [3]string
		return n, r.Scan(&n[0], &n[1], &n[2])
	})
	if err != nil {
		return nil, err
	}
	out := db.SchemaColumns{}
	for _, n := range names {
		out.Add(n[0], n[1], n[2])
	}
	return out, nil
}

func (c *conn) ForeignKeys(ctx context.Context, schema, table string) ([]db.ForeignKey, error) {
	const q = `SELECT con.conname, rn.nspname, rc.relname,
			ARRAY(SELECT a.attname::text
				FROM unnest(con.conkey) WITH ORDINALITY AS k(attnum, ord)
				JOIN pg_attribute a ON a.attrelid = con.conrelid AND a.attnum = k.attnum
				ORDER BY k.ord),
			ARRAY(SELECT a.attname::text
				FROM unnest(con.confkey) WITH ORDINALITY AS k(attnum, ord)
				JOIN pg_attribute a ON a.attrelid = con.confrelid AND a.attnum = k.attnum
				ORDER BY k.ord)
		FROM pg_constraint con
		JOIN pg_class c ON c.oid = con.conrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_class rc ON rc.oid = con.confrelid
		JOIN pg_namespace rn ON rn.oid = rc.relnamespace
		WHERE con.contype = 'f' AND n.nspname = $1 AND c.relname = $2
		ORDER BY con.conname`
	return collect(ctx, c.pool, q, func(r pgx.Rows) (db.ForeignKey, error) {
		var fk db.ForeignKey
		return fk, r.Scan(&fk.Name, &fk.RefSchema, &fk.RefTable, &fk.Columns, &fk.RefColumns)
	}, schema, table)
}

func collect[T any](ctx context.Context, pool *pgxpool.Pool, sql string, scan func(pgx.Rows) (T, error), args ...any) ([]T, error) {
	r, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	var out []T
	for r.Next() {
		v, err := scan(r)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, r.Err()
}
