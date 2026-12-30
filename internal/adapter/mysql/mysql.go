package mysql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/go-sql-driver/mysql"

	"github.com/vlnguyen910/goble/internal/adapter/sqlrows"
	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
)

func init() {
	db.Register(connstr.DriverMySQL, Open)
	db.RegisterClassifier(classify)
}

type conn struct {
	db *sql.DB
}

func Open(ctx context.Context, cfg connstr.ConnConfig) (db.Conn, error) {
	dsn, err := cfg.DSN()
	if err != nil {
		return nil, fmt.Errorf("mysql: %w", err)
	}
	mcfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("mysql: %w", err)
	}
	// Without this, an UPDATE that writes the current value reports 0 affected rows.
	mcfg.ClientFoundRows = true
	sqlDB, err := sql.Open("mysql", mcfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("mysql: open: %w", err)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("mysql: ping: %w", err)
	}
	return &conn{db: sqlDB}, nil
}

func (c *conn) Dialect() db.Dialect { return db.DialectMySQL }

func (c *conn) Ping(ctx context.Context) error { return c.db.PingContext(ctx) }

func (c *conn) Close() error { return c.db.Close() }

func (c *conn) Begin(ctx context.Context) (db.Tx, error) { return sqlrows.Begin(ctx, c.db) }

func (c *conn) Query(ctx context.Context, query string, args ...any) (db.Rows, error) {
	return sqlrows.Query(ctx, c.db, query, args...)
}

func (c *conn) Schemas(ctx context.Context) ([]string, error) {
	const q = `SELECT schema_name FROM information_schema.schemata
		WHERE schema_name NOT IN ('information_schema', 'performance_schema', 'mysql', 'sys')
		ORDER BY schema_name`
	return sqlrows.Collect(ctx, c.db, q, func(r *sql.Rows) (string, error) {
		var s string
		err := r.Scan(&s)
		return s, err
	})
}

func (c *conn) Tables(ctx context.Context, schema string) ([]db.Table, error) {
	const q = `SELECT table_name FROM information_schema.tables
		WHERE table_schema = ? AND table_type = 'BASE TABLE'
		ORDER BY table_name`
	return sqlrows.Collect(ctx, c.db, q, func(r *sql.Rows) (db.Table, error) {
		t := db.Table{Schema: schema}
		err := r.Scan(&t.Name)
		return t, err
	}, schema)
}

func (c *conn) Columns(ctx context.Context, schema, table string) ([]db.Column, error) {
	const q = `SELECT column_name, column_type, is_nullable = 'YES', column_default, column_key = 'PRI',
			extra LIKE '% GENERATED%'
		FROM information_schema.columns
		WHERE table_schema = ? AND table_name = ?
		ORDER BY ordinal_position`
	return sqlrows.Collect(ctx, c.db, q, func(r *sql.Rows) (db.Column, error) {
		var col db.Column
		err := r.Scan(&col.Name, &col.Type, &col.Nullable, &col.Default, &col.IsPK, &col.Generated)
		return col, err
	}, schema, table)
}

func (c *conn) ColumnNames(ctx context.Context) (db.SchemaColumns, error) {
	const q = `SELECT table_schema, table_name, column_name FROM information_schema.columns
		WHERE table_schema NOT IN ('information_schema', 'performance_schema', 'mysql', 'sys')
		ORDER BY table_schema, table_name, ordinal_position`
	names, err := sqlrows.Collect(ctx, c.db, q, func(r *sql.Rows) ([3]string, error) {
		var n [3]string
		err := r.Scan(&n[0], &n[1], &n[2])
		return n, err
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
	const q = `SELECT constraint_name, referenced_table_schema, referenced_table_name, column_name, referenced_column_name
		FROM information_schema.key_column_usage
		WHERE table_schema = ? AND table_name = ? AND referenced_table_name IS NOT NULL
		ORDER BY constraint_name, ordinal_position`
	parts, err := sqlrows.Collect(ctx, c.db, q, func(r *sql.Rows) (db.ForeignKey, error) {
		fk := db.ForeignKey{Columns: make([]string, 1), RefColumns: make([]string, 1)}
		err := r.Scan(&fk.Name, &fk.RefSchema, &fk.RefTable, &fk.Columns[0], &fk.RefColumns[0])
		return fk, err
	}, schema, table)
	if err != nil {
		return nil, err
	}
	var fks []db.ForeignKey
	for _, part := range parts {
		if n := len(fks); n > 0 && fks[n-1].Name == part.Name {
			fks[n-1].Columns = append(fks[n-1].Columns, part.Columns...)
			fks[n-1].RefColumns = append(fks[n-1].RefColumns, part.RefColumns...)
			continue
		}
		fks = append(fks, part)
	}
	return fks, nil
}
