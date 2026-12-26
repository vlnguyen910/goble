package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"golang.org/x/sync/errgroup"

	"github.com/vlnguyen910/goble/internal/db"
)

const (
	defaultLimit = 50
	maxPageSize  = 1000
)

var ErrTableNotFound = errors.New("table not found")

type Result struct {
	Columns   []db.Column `json:"columns"`
	Rows      [][]any     `json:"rows"`
	Truncated bool        `json:"truncated"`
}

type Page struct {
	Columns     []db.Column     `json:"columns"`
	ForeignKeys []db.ForeignKey `json:"foreign_keys"`
	Rows        [][]any         `json:"rows"`
	Total       int64           `json:"total"`
}

type ReferenceCount struct {
	Reference db.Reference `json:"reference"`
	Count     int64        `json:"count"`
}

type DatabaseService struct {
	sessions *Sessions
}

func NewDatabaseService(s *Sessions) *DatabaseService {
	return &DatabaseService{sessions: s}
}

func (s *DatabaseService) Schemas(ctx context.Context, id string) ([]string, error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return nil, err
	}
	return conn.Schemas(ctx)
}

func (s *DatabaseService) Tables(ctx context.Context, id, schema string) ([]db.Table, error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return nil, err
	}
	return conn.Tables(ctx, schema)
}

func (s *DatabaseService) Columns(ctx context.Context, id, schema, table string) ([]db.Column, error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return nil, err
	}
	return conn.Columns(ctx, schema, table)
}

func (s *DatabaseService) Query(ctx context.Context, id, sql string, limit int) (Result, error) {
	if limit <= 0 {
		limit = defaultLimit
	}

	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return Result{}, err
	}

	return run(ctx, conn, sql, nil, limit)
}

func (s *DatabaseService) Browse(ctx context.Context, id string, b db.Browse) (Page, error) {
	if b.Limit <= 0 {
		b.Limit = defaultLimit
	}
	b.Limit = min(b.Limit, maxPageSize)
	return s.browse(ctx, id, b, true)
}

func (s *DatabaseService) Row(ctx context.Context, id, schema, table string, key map[string]string) (Page, error) {
	if len(key) == 0 {
		return Page{}, errors.New("row lookup needs at least one key column")
	}
	filters := make([]db.Filter, 0, len(key))
	for _, col := range slices.Sorted(maps.Keys(key)) {
		filters = append(filters, db.Filter{Column: col, Op: db.OpEq, Value: key[col]})
	}
	return s.browse(ctx, id, db.Browse{Schema: schema, Table: table, Filters: filters, Limit: 1}, false)
}

func (s *DatabaseService) References(ctx context.Context, id, schema, table string, row map[string]string) ([]ReferenceCount, error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return nil, err
	}
	refs, err := conn.References(ctx, schema, table)
	if err != nil {
		return nil, err
	}

	out := make([]ReferenceCount, len(refs))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(4)
	for i, ref := range refs {
		out[i].Reference = ref
		filters, ok := keyFilters(ref.Columns, ref.RefColumns, row)
		if !ok {
			continue
		}
		g.Go(func() error {
			cols := make([]db.Column, len(ref.Columns))
			for j, name := range ref.Columns {
				cols[j] = db.Column{Name: name}
			}
			q, err := conn.Dialect().BuildBrowse(db.Browse{Schema: ref.Schema, Table: ref.Table, Filters: filters}, cols)
			if err != nil {
				return err
			}
			out[i].Count, err = count(gctx, conn, q.Count, q.Args)
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return out, nil
}

func keyFilters(cols, refCols []string, row map[string]string) ([]db.Filter, bool) {
	filters := make([]db.Filter, len(cols))
	for i, col := range cols {
		v, ok := row[refCols[i]]
		if !ok {
			return nil, false
		}
		filters[i] = db.Filter{Column: col, Op: db.OpEq, Value: v}
	}
	return filters, true
}

func (s *DatabaseService) browse(ctx context.Context, id string, b db.Browse, withCount bool) (Page, error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return Page{}, err
	}
	cols, err := conn.Columns(ctx, b.Schema, b.Table)
	if err != nil {
		return Page{}, err
	}
	if len(cols) == 0 {
		return Page{}, fmt.Errorf("%w: %s.%s", ErrTableNotFound, b.Schema, b.Table)
	}
	fks, err := conn.ForeignKeys(ctx, b.Schema, b.Table)
	if err != nil {
		return Page{}, err
	}
	q, err := conn.Dialect().BuildBrowse(b, cols)
	if err != nil {
		return Page{}, err
	}

	res, err := run(ctx, conn, q.Rows, q.Args, b.Limit)
	if err != nil {
		return Page{}, err
	}
	page := Page{Columns: withMeta(res.Columns, cols), ForeignKeys: fks, Rows: res.Rows}
	if page.ForeignKeys == nil {
		page.ForeignKeys = []db.ForeignKey{}
	}
	page.Total = int64(len(res.Rows))
	if withCount {
		page.Total, err = count(ctx, conn, q.Count, q.Args)
		if err != nil {
			return Page{}, err
		}
	}
	return page, nil
}

func run(ctx context.Context, conn db.Conn, sql string, args []any, limit int) (Result, error) {
	rows, err := conn.Query(ctx, sql, args...)
	if err != nil {
		return Result{}, err
	}
	defer rows.Close()

	res := Result{Columns: rows.Columns(), Rows: [][]any{}}
	for rows.Next() {
		if len(res.Rows) == limit {
			res.Truncated = true
			break
		}
		values, err := rows.Values()
		if err != nil {
			return Result{}, err
		}
		row := make([]any, len(values))
		for i, v := range values {
			row[i] = toCell(v)
		}
		res.Rows = append(res.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return Result{}, err
	}
	return res, nil
}

func withMeta(result, table []db.Column) []db.Column {
	out := make([]db.Column, len(result))
	for i, c := range result {
		out[i] = c
		if j := slices.IndexFunc(table, func(t db.Column) bool { return t.Name == c.Name }); j >= 0 {
			out[i] = table[j]
		}
	}
	return out
}

func count(ctx context.Context, conn db.Conn, sql string, args []any) (int64, error) {
	rows, err := conn.Query(ctx, sql, args...)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	if !rows.Next() {
		return 0, rows.Err()
	}
	v, err := rows.Values()
	if err != nil {
		return 0, err
	}
	if n, ok := v[0].(int64); ok {
		return n, nil
	}
	return strconv.ParseInt(fmt.Sprint(toCell(v[0])), 10, 64)
}
