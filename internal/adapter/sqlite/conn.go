package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/vlnguyen910/goble/internal/adapter/sqlrows"
	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
)

func init() {
	db.Register(connstr.DriverSQLite, Open)
}

type conn struct {
	db *sql.DB
}

func Open(ctx context.Context, cfg connstr.ConnConfig) (db.Conn, error) {
	dsn, err := cfg.DSN()
	if err != nil {
		return nil, fmt.Errorf("sqlite: %w", err)
	}
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlite: open: %w", err)
	}
	if strings.Contains(cfg.Database, ":memory:") {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("sqlite: ping: %w", err)
	}
	return &conn{db: sqlDB}, nil
}

func (c *conn) Dialect() db.Dialect { return db.DialectSQLite }

func (c *conn) Ping(ctx context.Context) error { return c.db.PingContext(ctx) }

func (c *conn) Close() error { return c.db.Close() }

func (c *conn) Query(ctx context.Context, query string, args ...any) (db.Rows, error) {
	return sqlrows.Query(ctx, c.db, query, args...)
}
