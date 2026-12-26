package mysql

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
	"github.com/vlnguyen910/goble/internal/db/sqlrows"
)

func init() {
	db.Register(connstr.DriverMySQL, Open)
}

type conn struct {
	db *sql.DB
}

func Open(ctx context.Context, cfg connstr.ConnConfig) (db.Conn, error) {
	dsn, err := cfg.DSN()
	if err != nil {
		return nil, fmt.Errorf("mysql: %w", err)
	}
	sqlDB, err := sql.Open("mysql", dsn)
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
	const q = `SELECT column_name, column_type, is_nullable = 'YES', column_default, column_key = 'PRI'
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
		if err := rows.Scan(&col.Name, &col.Type, &col.Nullable, &dflt, &col.IsPK); err != nil {
			return nil, err
		}
		if dflt.Valid {
			col.Default = &dflt.String
		}
		cols = append(cols, col)
	}
	return cols, rows.Err()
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

func (c *conn) References(ctx context.Context, schema, table string) ([]db.Reference, error) {
	const q = `SELECT table_schema, table_name, constraint_name, column_name, referenced_column_name
		FROM information_schema.key_column_usage
		WHERE referenced_table_schema = ? AND referenced_table_name = ?
		ORDER BY table_schema, table_name, constraint_name, ordinal_position`
	rows, err := c.db.QueryContext(ctx, q, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var refs []db.Reference
	for rows.Next() {
		var refSchema, refTable, name, col, refCol string
		if err := rows.Scan(&refSchema, &refTable, &name, &col, &refCol); err != nil {
			return nil, err
		}
		if n := len(refs); n > 0 && refs[n-1].Schema == refSchema && refs[n-1].Table == refTable && refs[n-1].Name == name {
			refs[n-1].Columns = append(refs[n-1].Columns, col)
			refs[n-1].RefColumns = append(refs[n-1].RefColumns, refCol)
			continue
		}
		refs = append(refs, db.Reference{
			Schema:     refSchema,
			Table:      refTable,
			Name:       name,
			Columns:    []string{col},
			RefColumns: []string{refCol},
		})
	}
	return refs, rows.Err()
}
