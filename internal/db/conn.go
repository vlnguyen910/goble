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

type SchemaColumns map[string]map[string][]string

func (s SchemaColumns) Add(schema, table, column string) {
	if s[schema] == nil {
		s[schema] = map[string][]string{}
	}
	s[schema][table] = append(s[schema][table], column)
}

type Rows interface {
	Columns() []Column
	Next() bool
	Values() ([]any, error)
	Err() error
	Close() error
}

type Pinger interface {
	Ping(ctx context.Context) error
}

type SchemaReader interface {
	Schemas(ctx context.Context) ([]string, error)
	Tables(ctx context.Context, schema string) ([]Table, error)
	Columns(ctx context.Context, schema, table string) ([]Column, error)
	ForeignKeys(ctx context.Context, schema, table string) ([]ForeignKey, error)
	ColumnNames(ctx context.Context) (SchemaColumns, error)
}

type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (Rows, error)
}

type Tx interface {
	Exec(ctx context.Context, sql string, args ...any) (int64, error)
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type SessionOptions struct {
	ReadOnly bool
	// MaxRows is a hint: adapters may use it to stop the server from sending rows nobody reads.
	MaxRows int
}

// Session is a dedicated connection, so transactions and session settings survive between queries.
type Session interface {
	Pinger
	io.Closer
	Query(ctx context.Context, sql string) (Rows, error)
	Affected(ctx context.Context) (int64, error)
	Begin(ctx context.Context) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
	InTx(ctx context.Context) bool
}

type Conn interface {
	Pinger
	SchemaReader
	Querier
	io.Closer
	Dialect() Dialect
	Begin(ctx context.Context) (Tx, error)
	Session(ctx context.Context, opts SessionOptions) (Session, error)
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
