package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
)

func init() {
	db.Register(connstr.DriverPostgres, Open)
}

type conn struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, cfg connstr.ConnConfig) (db.Conn, error) {
	dsn, err := cfg.DSN()
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}
	pool, err := pgxpool.New(ctx, dsn)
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

func (c *conn) Query(ctx context.Context, sql string, args ...any) (db.Rows, error) {
	r, err := c.pool.Query(ctx, sql, args...)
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
