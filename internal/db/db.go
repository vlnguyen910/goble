package db

import (
	"context"
	"io"
)

type Table struct {
	Schema string `json:"schema"`
	Name   string `json:"name"`
}

type Column struct {
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	Nullable bool    `json:"nullable"`
	IsPK     bool    `json:"is_pk"`
	Default  *string `json:"default"`
}

type ForeignKey struct {
	Name       string   `json:"name"`
	Columns    []string `json:"columns"`
	RefSchema  string   `json:"ref_schema"`
	RefTable   string   `json:"ref_table"`
	RefColumns []string `json:"ref_columns"`
}

type Reference struct {
	Schema     string   `json:"schema"`
	Table      string   `json:"table"`
	Name       string   `json:"name"`
	Columns    []string `json:"columns"`
	RefColumns []string `json:"ref_columns"`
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
	References(ctx context.Context, schema, table string) ([]Reference, error)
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
