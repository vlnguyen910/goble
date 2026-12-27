package db

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/vlnguyen910/goble/internal/connstr"
)

type Table struct {
	Schema string `json:"schema"`
	Name   string `json:"name"`
}

type Column struct {
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	Nullable  bool    `json:"nullable"`
	IsPK      bool    `json:"is_pk"`
	Generated bool    `json:"generated"`
	Default   *string `json:"default"`
}

type ForeignKey struct {
	Name       string   `json:"name"`
	Columns    []string `json:"columns"`
	RefSchema  string   `json:"ref_schema"`
	RefTable   string   `json:"ref_table"`
	RefColumns []string `json:"ref_columns"`
}

type Rows interface {
	Columns() []Column
	Next() bool
	Values() ([]any, error)
	Err() error
	Close() error
}

type cleanupRows struct {
	Rows
	cleanup func() error
}

func WithCleanup(r Rows, cleanup func() error) Rows {
	return &cleanupRows{Rows: r, cleanup: cleanup}
}

func (r *cleanupRows) Close() error {
	return errors.Join(r.Rows.Close(), r.cleanup())
}

type Pinger interface {
	Ping(ctx context.Context) error
}

type SchemaReader interface {
	Schemas(ctx context.Context) ([]string, error)
	Tables(ctx context.Context, schema string) ([]Table, error)
	Columns(ctx context.Context, schema, table string) ([]Column, error)
	ForeignKeys(ctx context.Context, schema, table string) ([]ForeignKey, error)
}

type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (Rows, error)
	QueryReadOnly(ctx context.Context, sql string, args ...any) (Rows, error)
}

type Tx interface {
	Exec(ctx context.Context, sql string, args ...any) (int64, error)
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type Conn interface {
	Pinger
	SchemaReader
	Querier
	io.Closer
	Dialect() Dialect
	Begin(ctx context.Context) (Tx, error)
}

var ErrDriverNotRegistered = errors.New("driver not registered")

type OpenFunc func(ctx context.Context, cfg connstr.ConnConfig) (Conn, error)

var openers = map[connstr.Driver]OpenFunc{}

func Register(d connstr.Driver, f OpenFunc) {
	if _, ok := openers[d]; ok {
		panic(fmt.Sprintf("db: driver %v registered twice", d))
	}
	openers[d] = f
}

func Open(ctx context.Context, cfg connstr.ConnConfig) (Conn, error) {
	f, ok := openers[cfg.Driver]
	if !ok {
		return nil, fmt.Errorf("%w: %v", ErrDriverNotRegistered, cfg.Driver)
	}
	conn, err := f(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open %v: %w", cfg.Driver, err)
	}
	return conn, nil
}
