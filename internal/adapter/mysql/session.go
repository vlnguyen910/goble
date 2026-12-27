package mysql

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/go-sql-driver/mysql"

	"github.com/vlnguyen910/goble/internal/adapter/sqlrows"
	"github.com/vlnguyen910/goble/internal/db"
)

const errDeadlock = 1213

var implicitCommit = []string{
	"ALTER", "ANALYZE", "CREATE", "DROP", "FLUSH", "GRANT", "LOCK", "OPTIMIZE", "RENAME", "REPAIR", "REVOKE", "TRUNCATE",
}

type session struct {
	*sqlrows.Session
	inTx bool
}

func (c *conn) Session(ctx context.Context, opts db.SessionOptions) (db.Session, error) {
	base, err := sqlrows.NewSession(ctx, c.db, "SELECT ROW_COUNT()")
	if err != nil {
		return nil, err
	}
	var setup []string
	if opts.ReadOnly {
		// DDL commits implicitly and would escape START TRANSACTION READ ONLY, so the whole session is read-only.
		setup = append(setup, "SET SESSION TRANSACTION READ ONLY")
	}
	if opts.MaxRows > 0 {
		setup = append(setup, fmt.Sprintf("SET SESSION sql_select_limit = %d", opts.MaxRows))
	}
	for _, q := range setup {
		if err := base.Exec(ctx, q); err != nil {
			return nil, errors.Join(err, base.Close())
		}
	}
	return &session{Session: base}, nil
}

func (s *session) Query(ctx context.Context, sql string) (db.Rows, error) {
	rows, err := s.Session.Query(ctx, sql)
	if err != nil {
		var myErr *mysql.MySQLError
		if errors.As(err, &myErr) && myErr.Number == errDeadlock {
			s.inTx = false
		}
		return nil, err
	}
	s.track(sql)
	return rows, nil
}

func (s *session) track(sql string) {
	words := append(db.DialectMySQL.LeadingWords(sql, 3), "", "")
	switch {
	case words[0] == "BEGIN", words[0] == "START" && words[1] == "TRANSACTION":
		s.inTx = true
	case words[0] == "COMMIT", words[0] == "ROLLBACK" && !slices.Contains(words, "TO"):
		s.inTx = false
	case slices.Contains(implicitCommit, words[0]) && words[1] != "TEMPORARY":
		s.inTx = false
	}
}

func (s *session) Begin(ctx context.Context) error {
	err := s.Session.Begin(ctx)
	s.inTx = err == nil
	return err
}

func (s *session) Commit(ctx context.Context) error {
	err := s.Session.Commit(ctx)
	if err == nil {
		s.inTx = false
	}
	return err
}

func (s *session) Rollback(ctx context.Context) error {
	err := s.Session.Rollback(ctx)
	if err == nil {
		s.inTx = false
	}
	return err
}

func (s *session) InTx(context.Context) bool { return s.inTx }
