package sqlrows

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"

	"github.com/vlnguyen910/goble/internal/db"
)

type sessionConn interface {
	Queryer
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	PingContext(ctx context.Context) error
}

type Session struct {
	conn        sessionConn
	affectedSQL string
	release     func() error
}

func NewSession(ctx context.Context, d *sql.DB, affectedSQL string) (*Session, error) {
	c, err := d.Conn(ctx)
	if err != nil {
		return nil, err
	}
	return &Session{conn: c, affectedSQL: affectedSQL, release: func() error {
		// ErrBadConn makes database/sql close the connection instead of pooling its leftover session state.
		if err := c.Raw(func(any) error { return driver.ErrBadConn }); !errors.Is(err, driver.ErrBadConn) && !errors.Is(err, sql.ErrConnDone) {
			return err
		}
		return nil
	}}, nil
}

func NewSharedSession(d *sql.DB, affectedSQL string, release func() error) *Session {
	return &Session{conn: d, affectedSQL: affectedSQL, release: release}
}

func (s *Session) Exec(ctx context.Context, query string) error {
	_, err := s.conn.ExecContext(ctx, query)
	return err
}

func (s *Session) Query(ctx context.Context, query string) (db.Rows, error) {
	return Query(ctx, s.conn, query)
}

func (s *Session) Affected(ctx context.Context) (int64, error) {
	rows, err := s.conn.QueryContext(ctx, s.affectedSQL)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var n int64
	if rows.Next() {
		err = rows.Scan(&n)
	}
	return n, errors.Join(err, rows.Err())
}

func (s *Session) Begin(ctx context.Context) error { return s.Exec(ctx, "BEGIN") }

func (s *Session) Commit(ctx context.Context) error { return s.Exec(ctx, "COMMIT") }

func (s *Session) Rollback(ctx context.Context) error { return s.Exec(ctx, "ROLLBACK") }

func (s *Session) Ping(ctx context.Context) error { return s.conn.PingContext(ctx) }

func (s *Session) Close() error { return s.release() }
