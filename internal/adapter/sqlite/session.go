package sqlite

import (
	"context"
	"errors"

	"github.com/vlnguyen910/goble/internal/adapter/sqlrows"
	"github.com/vlnguyen910/goble/internal/db"
)

const affectedSQL = "SELECT changes()"

type session struct {
	*sqlrows.Session
}

func (c *conn) Session(ctx context.Context, opts db.SessionOptions) (db.Session, error) {
	s := session{}
	if c.memory {
		// An in-memory database lives in its only connection, so the session has to share it.
		s.Session = sqlrows.NewSharedSession(c.db, affectedSQL, func() error {
			if s.InTx(context.Background()) {
				s.Rollback(context.Background())
			}
			return s.Exec(context.Background(), "PRAGMA query_only = OFF")
		})
	} else {
		base, err := sqlrows.NewSession(ctx, c.db, affectedSQL)
		if err != nil {
			return nil, err
		}
		s.Session = base
	}
	if opts.ReadOnly {
		// The driver ignores sql.TxOptions.ReadOnly.
		if err := s.Exec(ctx, "PRAGMA query_only = ON"); err != nil {
			return nil, errors.Join(err, s.Close())
		}
	}
	return s, nil
}

// SQLite can end a transaction on its own after an error, so ask it: a nested BEGIN always fails.
func (s session) InTx(ctx context.Context) bool {
	ctx = context.WithoutCancel(ctx)
	if err := s.Begin(ctx); err != nil {
		return true
	}
	s.Rollback(ctx)
	return false
}
