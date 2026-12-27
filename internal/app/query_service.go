package app

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/vlnguyen910/goble/internal/db"
	"github.com/vlnguyen910/goble/internal/storage"
)

const (
	defaultQueryLimit = 500
	maxQueryLimit     = 5000
	pingTimeout       = 3 * time.Second
)

var (
	ErrEmptyScript   = errors.New("no SQL statement to run")
	ErrUnsavedConn   = errors.New("save the connection before saving queries")
	ErrNameRequired  = errors.New("name is required")
	ErrOneStatement  = errors.New("export needs exactly one statement")
	ErrNoColumns     = errors.New("statement returns no columns")
	ErrNoTransaction = errors.New("no open transaction")
)

type RunOptions struct {
	Manual bool `json:"manual"`
	Limit  int  `json:"limit"`
}

type StatementResult struct {
	QueryResult
	SQL        string `json:"sql"`
	Affected   *int64 `json:"affected"`
	DurationMs int64  `json:"duration_ms"`
	Error      string `json:"error"`
}

type ScriptResult struct {
	Statements []StatementResult `json:"statements"`
	InTx       bool              `json:"in_tx"`
	TxLost     bool              `json:"tx_lost"`
}

type QueryService struct {
	store    *storage.Store
	queries  *storage.QueryStore
	sessions *Sessions
}

func NewQueryService(s *storage.Store, q *storage.QueryStore, p *Sessions) *QueryService {
	return &QueryService{store: s, queries: q, sessions: p}
}

func (s *QueryService) RunScript(ctx context.Context, id, tabID, script string, opts RunOptions) (ScriptResult, error) {
	if opts.Limit <= 0 {
		opts.Limit = defaultQueryLimit
	}
	opts.Limit = min(opts.Limit, maxQueryLimit)

	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return ScriptResult{}, err
	}
	stmts := conn.Dialect().SplitScript(script)
	if len(stmts) == 0 {
		return ScriptResult{}, ErrEmptyScript
	}
	tab := s.sessions.tab(id, tabID, true)
	if tab == nil {
		return ScriptResult{}, ErrNotConnected
	}
	return tab.run(ctx, conn, s.sessions.ReadOnly(id), stmts, opts)
}

func (s *QueryService) Commit(ctx context.Context, id, tabID string) error {
	return s.finish(ctx, id, tabID, db.Session.Commit)
}

func (s *QueryService) Rollback(ctx context.Context, id, tabID string) error {
	return s.finish(ctx, id, tabID, db.Session.Rollback)
}

func (s *QueryService) finish(ctx context.Context, id, tabID string, end func(db.Session, context.Context) error) error {
	tab := s.sessions.tab(id, tabID, false)
	if tab == nil {
		return ErrNoTransaction
	}
	return tab.finish(ctx, end)
}

func (s *QueryService) InTx(ctx context.Context, id, tabID string) bool {
	tab := s.sessions.tab(id, tabID, false)
	return tab != nil && tab.inTx(ctx)
}

func (s *QueryService) CloseTab(id, tabID string) error {
	if tab := s.sessions.removeTab(id, tabID); tab != nil {
		return tab.close()
	}
	return nil
}

func (s *QueryService) ColumnNames(ctx context.Context, id string) (db.SchemaColumns, error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return nil, err
	}
	return conn.ColumnNames(ctx)
}

func (s *QueryService) ListSaved(connID string) ([]storage.SavedQuery, error) {
	return s.queries.List(connID)
}

func (s *QueryService) SaveQuery(q storage.SavedQuery) (storage.SavedQuery, error) {
	q.Name = strings.TrimSpace(q.Name)
	if q.Name == "" {
		return storage.SavedQuery{}, ErrNameRequired
	}
	if _, err := s.store.Get(q.ConnID); errors.Is(err, storage.ErrNotFound) {
		return storage.SavedQuery{}, ErrUnsavedConn
	} else if err != nil {
		return storage.SavedQuery{}, err
	}
	return s.queries.Save(q)
}

func (s *QueryService) DeleteSaved(queryID string) error {
	return s.queries.Delete(queryID)
}

func (s *QueryService) CancelRun(id, tabID string) {
	if tab := s.sessions.tab(id, tabID, false); tab != nil {
		tab.cancelRun()
	}
}

type queryTab struct {
	mu       sync.Mutex
	sess     db.Session
	readOnly bool

	stopMu sync.Mutex
	stop   context.CancelFunc
	closed bool
}

func (t *queryTab) run(ctx context.Context, conn db.Conn, readOnly bool, stmts []string, opts RunOptions) (ScriptResult, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	t.stopMu.Lock()
	t.stop = cancel
	closed := t.closed
	t.stopMu.Unlock()
	if closed {
		return ScriptResult{}, ErrNotConnected
	}

	if err := t.prepare(ctx, conn, readOnly, opts.Limit); err != nil {
		return ScriptResult{}, err
	}
	res := ScriptResult{Statements: []StatementResult{}}
	for _, sql := range stmts {
		st := t.exec(ctx, conn.Dialect(), sql, opts)
		res.Statements = append(res.Statements, st)
		if st.Error != "" {
			break
		}
	}
	res.TxLost = !t.alive()
	res.InTx = t.sess != nil && t.sess.InTx(ctx)
	return res, nil
}

func (t *queryTab) prepare(ctx context.Context, conn db.Conn, readOnly bool, limit int) error {
	if t.sess != nil && (t.readOnly != readOnly || !t.sess.InTx(ctx) && t.sess.Ping(ctx) != nil) {
		t.sess.Close()
		t.sess = nil
	}
	if t.sess != nil {
		return nil
	}
	sess, err := conn.Session(ctx, db.SessionOptions{ReadOnly: readOnly, MaxRows: limit + 1})
	if err != nil {
		return err
	}
	t.sess, t.readOnly = sess, readOnly
	return nil
}

func (t *queryTab) exec(ctx context.Context, d db.Dialect, sql string, opts RunOptions) (res StatementResult) {
	res = StatementResult{SQL: sql, QueryResult: QueryResult{Columns: []db.Column{}, Rows: [][]any{}}}
	start := time.Now()
	var err error
	defer func() {
		if err != nil {
			res.Error = err.Error()
		}
		res.DurationMs = time.Since(start).Milliseconds()
	}()

	word := append(d.LeadingWords(sql, 1), "")[0]
	if opts.Manual && !t.sess.InTx(ctx) && !slices.Contains([]string{"BEGIN", "START", "COMMIT", "ROLLBACK", "END"}, word) {
		if err = t.sess.Begin(ctx); err != nil {
			return
		}
	}
	rows, err := t.sess.Query(ctx, sql)
	if err != nil {
		return
	}
	data, err := collectRows(rows, opts.Limit)
	if err = errors.Join(err, rows.Close()); err != nil {
		return
	}
	if data.Columns != nil {
		res.QueryResult = data
	}
	if len(data.Columns) == 0 && slices.Contains([]string{"INSERT", "UPDATE", "DELETE", "REPLACE", "MERGE"}, word) {
		var n int64
		if n, err = t.sess.Affected(ctx); err != nil {
			return
		}
		res.Affected = &n
	}
	return
}

func (t *queryTab) alive() bool {
	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()
	if t.sess.Ping(ctx) == nil {
		return true
	}
	t.sess.Close()
	t.sess = nil
	return false
}

func (t *queryTab) inTx(ctx context.Context) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.sess != nil && t.sess.InTx(ctx)
}

func (t *queryTab) finish(ctx context.Context, end func(db.Session, context.Context) error) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.sess == nil || !t.sess.InTx(ctx) {
		return ErrNoTransaction
	}
	return end(t.sess, ctx)
}

func (t *queryTab) close() error {
	t.stopMu.Lock()
	t.closed = true
	if t.stop != nil {
		t.stop()
	}
	t.stopMu.Unlock()

	t.mu.Lock()
	defer t.mu.Unlock()
	if t.sess == nil {
		return nil
	}
	err := t.sess.Close()
	t.sess = nil
	return err
}

func (t *queryTab) cancelRun() {
	t.stopMu.Lock()
	defer t.stopMu.Unlock()
	if t.stop != nil {
		t.stop()
	}
}
