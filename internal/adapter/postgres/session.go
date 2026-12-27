package postgres

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/vlnguyen910/goble/internal/db"
)

const txIdle = 'I'

type session struct {
	conn     *pgx.Conn
	readOnly bool
	last     pgx.Rows
}

func (c *conn) Session(ctx context.Context, opts db.SessionOptions) (db.Session, error) {
	pc, err := c.pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	return &session{conn: pc.Hijack(), readOnly: opts.ReadOnly}, nil
}

func (s *session) Query(ctx context.Context, sql string) (db.Rows, error) {
	wrapped := s.readOnly && !s.InTx(ctx)
	if wrapped {
		if err := s.Begin(ctx); err != nil {
			return nil, err
		}
	}
	unwrap := func() error {
		if wrapped && s.InTx(ctx) {
			return s.Rollback(context.WithoutCancel(ctx))
		}
		return nil
	}

	words := db.DialectPostgres.LeadingWords(sql, 1)
	stoppable := !s.InTx(ctx) || wrapped
	stoppable = stoppable && len(words) > 0 && slices.Contains([]string{"SELECT", "TABLE", "VALUES"}, words[0])

	queryCtx, cancel := context.WithCancel(ctx)
	r, err := query(queryCtx, s.conn, sql, pgx.QueryExecModeDescribeExec)
	if err != nil {
		cancel()
		return nil, errors.Join(err, unwrap())
	}
	s.last = r.(*rows).rows
	return &sessionRows{Rows: r, cancel: cancel, stoppable: stoppable, unwrap: unwrap}, nil
}

type sessionRows struct {
	db.Rows
	cancel    context.CancelFunc
	stoppable bool
	done      bool
	unwrap    func() error
}

func (r *sessionRows) Next() bool {
	ok := r.Rows.Next()
	r.done = !ok
	return ok
}

// Closing pgx rows early reads every remaining row, so an unfinished SELECT is cancelled on the server instead.
func (r *sessionRows) Close() error {
	defer r.cancel()
	if !r.done && r.stoppable {
		r.cancel()
		r.Rows.Close()
		return r.unwrap()
	}
	return errors.Join(r.Rows.Close(), r.unwrap())
}

func (s *session) Affected(context.Context) (int64, error) {
	if s.last == nil {
		return 0, nil
	}
	return s.last.CommandTag().RowsAffected(), nil
}

func (s *session) Begin(ctx context.Context) error {
	sql := "BEGIN"
	if s.readOnly {
		sql = "BEGIN READ ONLY"
	}
	_, err := s.conn.Exec(ctx, sql)
	return err
}

func (s *session) Commit(ctx context.Context) error {
	tag, err := s.conn.Exec(ctx, "COMMIT")
	if err != nil {
		return err
	}
	if tag.String() == "ROLLBACK" {
		return errors.New("a statement in this transaction failed, so it was rolled back")
	}
	return nil
}

func (s *session) Rollback(ctx context.Context) error {
	_, err := s.conn.Exec(ctx, "ROLLBACK")
	return err
}

func (s *session) InTx(context.Context) bool { return s.conn.PgConn().TxStatus() != txIdle }

func (s *session) Ping(ctx context.Context) error { return s.conn.Ping(ctx) }

func (s *session) Close() error { return s.conn.Close(context.Background()) }
