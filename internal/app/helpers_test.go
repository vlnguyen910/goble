package app_test

import (
	"path/filepath"
	"testing"

	"github.com/vlnguyen910/goble/internal/app"
	_ "github.com/vlnguyen910/goble/internal/db/sqlite"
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
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	secrets := keychain.NewMemory()
	store := storage.New(filepath.Join(dir, "connections.json"), secrets)
	sessions := app.NewSessions(store)
	t.Cleanup(func() { sessions.DisconnectAll() })
	return &env{
		dir:      dir,
		store:    store,
		secrets:  secrets,
		sessions: sessions,
		conns:    app.NewConnectionService(store, sessions),
		dbs:      app.NewDatabaseService(sessions),
	}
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
