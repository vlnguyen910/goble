package sqlrows

import (
	"context"
	"database/sql"
	"strings"

	"github.com/vlnguyen910/goble/internal/db"
)

type Queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

type rows struct {
	rows    *sql.Rows
	columns []db.Column
	binary  []bool
}

func Query(ctx context.Context, q Queryer, query string, args ...any) (db.Rows, error) {
	r, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	types, err := r.ColumnTypes()
	if err != nil {
		r.Close()
		return nil, err
	}

	out := &rows{rows: r}
	for _, t := range types {
		nullable, ok := t.Nullable()
		out.columns = append(out.columns, db.Column{
			Name:     t.Name(),
			Type:     t.DatabaseTypeName(),
			Nullable: nullable || !ok,
		})
		name := strings.ToUpper(t.DatabaseTypeName())
		out.binary = append(out.binary, strings.Contains(name, "BLOB") || strings.Contains(name, "BINARY"))
	}
	return out, nil
}

func (r *rows) Columns() []db.Column { return r.columns }

func (r *rows) Next() bool { return r.rows.Next() }

func (r *rows) Values() ([]any, error) {
	values := make([]any, len(r.columns))
	ptrs := make([]any, len(values))
	for i := range values {
		ptrs[i] = &values[i]
	}
	if err := r.rows.Scan(ptrs...); err != nil {
		return nil, err
	}
	for i, v := range values {
		// MySQL returns text columns as []byte; only real binary columns should stay raw.
		if b, ok := v.([]byte); ok && !r.binary[i] {
			values[i] = string(b)
		}
	}
	return values, nil
}

func (r *rows) Err() error { return r.rows.Err() }

func (r *rows) Close() error {
	if err := r.rows.Close(); err != nil {
		return err
	}
	return r.rows.Err()
}
