package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vlnguyen910/goble/internal/db"
)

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
			pk.is_pk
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
		return col, r.Scan(&col.Name, &col.Type, &col.Nullable, &col.Default, &col.IsPK)
	}, schema, table)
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
