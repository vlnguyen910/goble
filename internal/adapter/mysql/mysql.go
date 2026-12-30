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
	rows, err := c.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schemas []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		schemas = append(schemas, s)
	}
	return schemas, rows.Err()
}

func (c *conn) Tables(ctx context.Context, schema string) ([]db.Table, error) {
	const q = `SELECT table_name FROM information_schema.tables
		WHERE table_schema = ? AND table_type = 'BASE TABLE'
		ORDER BY table_name`
	rows, err := c.db.QueryContext(ctx, q, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []db.Table
	for rows.Next() {
		t := db.Table{Schema: schema}
		if err := rows.Scan(&t.Name); err != nil {
			return nil, err
		}
		tables = append(tables, t)
	}
	return tables, rows.Err()
}

func (c *conn) Columns(ctx context.Context, schema, table string) ([]db.Column, error) {
	const q = `SELECT column_name, column_type, is_nullable = 'YES', column_default, column_key = 'PRI',
			extra LIKE '% GENERATED%'
		FROM information_schema.columns
		WHERE table_schema = ? AND table_name = ?
		ORDER BY ordinal_position`
	rows, err := c.db.QueryContext(ctx, q, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cols []db.Column
	for rows.Next() {
		var col db.Column
		var dflt sql.NullString
		if err := rows.Scan(&col.Name, &col.Type, &col.Nullable, &dflt, &col.IsPK, &col.Generated); err != nil {
			return nil, err
		}
		if dflt.Valid {
			col.Default = &dflt.String
		}
		cols = append(cols, col)
	}
	return cols, rows.Err()
}

func (c *conn) ColumnNames(ctx context.Context) (db.SchemaColumns, error) {
	const q = `SELECT table_schema, table_name, column_name FROM information_schema.columns
		WHERE table_schema NOT IN ('information_schema', 'performance_schema', 'mysql', 'sys')
		ORDER BY table_schema, table_name, ordinal_position`
	rows, err := c.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := db.SchemaColumns{}
	for rows.Next() {
		var schema, table, column string
		if err := rows.Scan(&schema, &table, &column); err != nil {
			return nil, err
		}
		out.Add(schema, table, column)
	}
	return out, rows.Err()
}

func (c *conn) ForeignKeys(ctx context.Context, schema, table string) ([]db.ForeignKey, error) {
	const q = `SELECT constraint_name, referenced_table_schema, referenced_table_name, column_name, referenced_column_name
		FROM information_schema.key_column_usage
		WHERE table_schema = ? AND table_name = ? AND referenced_table_name IS NOT NULL
		ORDER BY constraint_name, ordinal_position`
	rows, err := c.db.QueryContext(ctx, q, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var fks []db.ForeignKey
	for rows.Next() {
		var name, refSchema, refTable, col, refCol string
		if err := rows.Scan(&name, &refSchema, &refTable, &col, &refCol); err != nil {
			return nil, err
		}
		if n := len(fks); n > 0 && fks[n-1].Name == name {
			fks[n-1].Columns = append(fks[n-1].Columns, col)
			fks[n-1].RefColumns = append(fks[n-1].RefColumns, refCol)
			continue
		}
		fks = append(fks, db.ForeignKey{
			Name:       name,
			Columns:    []string{col},
			RefSchema:  refSchema,
			RefTable:   refTable,
			RefColumns: []string{refCol},
		})
	}
	return fks, rows.Err()
}
