package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/vlnguyen910/goble/internal/db"
)

const (
	defaultLimit = 50
	maxPageSize  = 1000
)

var (
	ErrTableNotFound = errors.New("table not found")
	ErrReadOnly      = errors.New("connection is read-only")
	ErrRowNotMatched = errors.New("row no longer matches its primary key")
)

type QueryResult struct {
	Columns   []db.Column `json:"columns"`
	Rows      [][]any     `json:"rows"`
	Truncated bool        `json:"truncated"`
}

type TablePage struct {
	Columns     []db.Column     `json:"columns"`
	ForeignKeys []db.ForeignKey `json:"foreign_keys"`
	Rows        [][]any         `json:"rows"`
	Total       int64           `json:"total"`
}

type DatabaseService struct {
	sessions *Sessions
}

func NewDatabaseService(s *Sessions) *DatabaseService {
	return &DatabaseService{sessions: s}
}

func (s *DatabaseService) ListSchemas(ctx context.Context, id string) ([]string, error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return nil, err
	}
	return conn.Schemas(ctx)
}

func (s *DatabaseService) ListTables(ctx context.Context, id, schema string) ([]db.Table, error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return nil, err
	}
	return conn.Tables(ctx, schema)
}

func (s *DatabaseService) ListColumns(ctx context.Context, id, schema, table string) ([]db.Column, error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return nil, err
	}
	return conn.Columns(ctx, schema, table)
}

func (s *DatabaseService) RunQuery(ctx context.Context, id, sql string, limit int) (QueryResult, error) {
	if limit <= 0 {
		limit = defaultLimit
	}

	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return QueryResult{}, err
	}

	query := conn.Query
	if s.sessions.ReadOnly(id) {
		query = conn.QueryReadOnly
	}
	return collectRows(ctx, query, sql, nil, limit)
}

func (s *DatabaseService) FetchTablePage(ctx context.Context, id string, b db.Browse) (TablePage, error) {
	if b.Limit <= 0 {
		b.Limit = defaultLimit
	}
	b.Limit = min(b.Limit, maxPageSize)
	return s.fetchPage(ctx, id, b, true)
}

func (s *DatabaseService) FindRowByKey(ctx context.Context, id, schema, table string, key map[string]string) (TablePage, error) {
	if len(key) == 0 {
		return TablePage{}, errors.New("row lookup needs at least one key column")
	}
	filters := make([]db.Filter, 0, len(key))
	for _, col := range slices.Sorted(maps.Keys(key)) {
		filters = append(filters, db.Filter{Column: col, Op: db.OpEq, Value: key[col]})
	}
	return s.fetchPage(ctx, id, db.Browse{Schema: schema, Table: table, Filters: filters, Limit: 1}, false)
}

func (s *DatabaseService) PreviewChanges(ctx context.Context, id, schema, table string, changes []db.Change) ([]string, error) {
	_, stmts, err := s.buildChanges(ctx, id, schema, table, changes)
	if err != nil {
		return nil, err
	}
	previews := make([]string, len(stmts))
	for i, st := range stmts {
		previews[i] = st.Preview + ";"
	}
	return previews, nil
}

func (s *DatabaseService) ApplyChanges(ctx context.Context, id, schema, table string, changes []db.Change) (int64, error) {
	conn, stmts, err := s.buildChanges(ctx, id, schema, table, changes)
	if err != nil {
		return 0, err
	}
	if s.sessions.ReadOnly(id) {
		return 0, ErrReadOnly
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var affected int64
	for i, st := range stmts {
		n, err := tx.Exec(ctx, st.SQL, st.Args...)
		if err != nil {
			return 0, fmt.Errorf("change %d: %w", i+1, err)
		}
		if n != 1 {
			return 0, fmt.Errorf("change %d: %w (%d rows affected)", i+1, ErrRowNotMatched, n)
		}
		affected += n
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return affected, nil
}

func (s *DatabaseService) buildChanges(ctx context.Context, id, schema, table string, changes []db.Change) (db.Conn, []db.Statement, error) {
	if len(changes) == 0 {
		return nil, nil, errors.New("no changes to apply")
	}
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	cols, err := conn.Columns(ctx, schema, table)
	if err != nil {
		return nil, nil, err
	}
	if len(cols) == 0 {
		return nil, nil, fmt.Errorf("%w: %s.%s", ErrTableNotFound, schema, table)
	}
	stmts := make([]db.Statement, len(changes))
	for i, c := range changes {
		stmts[i], err = conn.Dialect().BuildChange(schema, table, c, cols)
		if err != nil {
			return nil, nil, fmt.Errorf("change %d: %w", i+1, err)
		}
	}
	return conn, stmts, nil
}

func (s *DatabaseService) fetchPage(ctx context.Context, id string, b db.Browse, withCount bool) (TablePage, error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return TablePage{}, err
	}
	cols, err := conn.Columns(ctx, b.Schema, b.Table)
	if err != nil {
		return TablePage{}, err
	}
	if len(cols) == 0 {
		return TablePage{}, fmt.Errorf("%w: %s.%s", ErrTableNotFound, b.Schema, b.Table)
	}
	fks, err := conn.ForeignKeys(ctx, b.Schema, b.Table)
	if err != nil {
		return TablePage{}, err
	}
	q, err := conn.Dialect().BuildBrowse(b, cols)
	if err != nil {
		return TablePage{}, err
	}

	res, err := collectRows(ctx, conn.Query, q.Rows, q.Args, b.Limit)
	if err != nil {
		return TablePage{}, err
	}
	page := TablePage{Columns: mergeColumnMeta(res.Columns, cols), ForeignKeys: fks, Rows: res.Rows}
	if page.ForeignKeys == nil {
		page.ForeignKeys = []db.ForeignKey{}
	}
	page.Total = int64(len(res.Rows))
	if withCount {
		page.Total, err = queryCount(ctx, conn, q.Count, q.Args)
		if err != nil {
			return TablePage{}, err
		}
	}
	return page, nil
}

type queryFunc func(ctx context.Context, sql string, args ...any) (db.Rows, error)

func collectRows(ctx context.Context, query queryFunc, sql string, args []any, limit int) (QueryResult, error) {
	rows, err := query(ctx, sql, args...)
	if err != nil {
		return QueryResult{}, err
	}
	defer rows.Close()

	res := QueryResult{Columns: rows.Columns(), Rows: [][]any{}}
	for rows.Next() {
		if len(res.Rows) == limit {
			res.Truncated = true
			break
		}
		values, err := rows.Values()
		if err != nil {
			return QueryResult{}, err
		}
		row := make([]any, len(values))
		for i, v := range values {
			row[i] = toCell(v)
		}
		res.Rows = append(res.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return QueryResult{}, err
	}
	return res, nil
}

func mergeColumnMeta(result, table []db.Column) []db.Column {
	out := make([]db.Column, len(result))
	for i, c := range result {
		out[i] = c
		if j := slices.IndexFunc(table, func(t db.Column) bool { return t.Name == c.Name }); j >= 0 {
			out[i] = table[j]
		}
	}
	return out
}

func queryCount(ctx context.Context, conn db.Conn, sql string, args []any) (int64, error) {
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
