package sqlrows

import (
	"context"
	"database/sql"

	"github.com/vlnguyen910/goble/internal/db"
)

type tx struct {
	tx *sql.Tx
}

func Begin(ctx context.Context, d *sql.DB) (db.Tx, error) {
	t, err := d.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	return tx{tx: t}, nil
}

func (t tx) Exec(ctx context.Context, query string, args ...any) (int64, error) {
	res, err := t.tx.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (t tx) Commit(context.Context) error { return t.tx.Commit() }

func (t tx) Rollback(context.Context) error { return t.tx.Rollback() }
