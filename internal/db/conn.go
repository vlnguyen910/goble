package db

import (
	"context"
	"io"
)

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
}

type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (Rows, error)
}

type Conn interface {
	Pinger
	SchemaReader
	Querier
	io.Closer
	Dialect() Dialect
}
