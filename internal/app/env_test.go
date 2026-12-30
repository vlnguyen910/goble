package app_test

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"testing"

	_ "github.com/vlnguyen910/goble/internal/adapter/sqlite"
	"github.com/vlnguyen910/goble/internal/app"
	"github.com/vlnguyen910/goble/internal/db"
	"github.com/vlnguyen910/goble/internal/keychain"
	"github.com/vlnguyen910/goble/internal/storage"
)

type env struct {
	dir      string
	store    *storage.Store
	secrets  *keychain.Memory
	sessions *app.Sessions
	conns    *app.ConnectionService
	dbs      *app.DatabaseService
	queries  *app.QueryService
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	mem := keychain.NewMemory()
	store := storage.New(filepath.Join(dir, "connections.json"), mem)
	saved := storage.NewQueryStore(filepath.Join(dir, "queries.json"))
	sessions := app.NewSessions(slog.New(slog.DiscardHandler))
	t.Cleanup(func() { sessions.DisconnectAll() })
	return &env{
		dir:      dir,
		store:    store,
		secrets:  mem,
		sessions: sessions,
		conns:    app.NewConnectionService(store, saved, sessions),
		dbs:      app.NewDatabaseService(sessions),
		queries:  app.NewQueryService(store, saved, sessions),
	}
}

func (e *env) runQuery(ctx context.Context, id, sql string, limit int) (app.StatementResult, error) {
	res, err := e.queries.RunScript(ctx, id, "test", sql, app.RunOptions{Limit: limit})
	if err != nil {
		return app.StatementResult{}, err
	}
	last := res.Statements[len(res.Statements)-1]
	if last.Error != "" {
		return last, errors.New(last.Error)
	}
	return last, nil
}

func (e *env) sqliteForm(name string) app.ConnForm {
	return app.ConnForm{
		Name:     name,
		Driver:   "sqlite",
		Database: filepath.Join(e.dir, name+".db"),
	}
}

func (e *env) saveSQLite(t *testing.T, name string) storage.SavedConn {
	t.Helper()
	c, err := e.conns.Save(e.sqliteForm(name))
	if err != nil {
		t.Fatalf("save %s: %v", name, err)
	}
	return c
}

func (e *env) connectSQLite(t *testing.T, name string) (string, db.Conn) {
	t.Helper()
	f := e.sqliteForm(name)
	f.ID = e.saveSQLite(t, name).ID
	id, err := e.conns.Connect(context.Background(), f)
	if err != nil {
		t.Fatalf("connect %s: %v", name, err)
	}
	conn, err := e.sessions.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	return id, conn
}
