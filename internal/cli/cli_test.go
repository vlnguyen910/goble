package cli_test

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vlnguyen910/goble/internal/cli"
	_ "github.com/vlnguyen910/goble/internal/db/sqlite"
	"github.com/vlnguyen910/goble/internal/keychain"
	"github.com/vlnguyen910/goble/internal/storage"
)

type env struct {
	app     *cli.App
	out     *bytes.Buffer
	secrets *keychain.Memory
	dbURL   string
}

func newEnv(t *testing.T, stdin string) *env {
	t.Helper()
	dir := t.TempDir()
	secrets := keychain.NewMemory()
	out := &bytes.Buffer{}
	return &env{
		app: &cli.App{
			Store: storage.New(filepath.Join(dir, "connections.json"), secrets),
			In:    strings.NewReader(stdin),
			Out:   out,
		},
		out:     out,
		secrets: secrets,
		dbURL:   "sqlite://" + filepath.Join(dir, "test.db"),
	}
}

func (e *env) run(t *testing.T, args ...string) string {
	t.Helper()
	e.out.Reset()
	if err := e.app.Run(context.Background(), args); err != nil {
		t.Fatalf("goble %v: %v", args, err)
	}
	return e.out.String()
}

func TestAddListRemove(t *testing.T) {
	e := newEnv(t, "")

	e.run(t, "add", "local", e.dbURL)
	if got := e.run(t, "list"); !strings.Contains(got, "local") || !strings.Contains(got, "sqlite") {
		t.Errorf("list output missing the connection:\n%s", got)
	}

	e.run(t, "rm", "local")
	if got := e.run(t, "list"); strings.Contains(got, "local") {
		t.Errorf("connection still listed after rm:\n%s", got)
	}
}

func TestAddDuplicateName(t *testing.T) {
	e := newEnv(t, "")
	e.run(t, "add", "local", e.dbURL)

	err := e.app.Run(context.Background(), []string{"add", "local", e.dbURL})
	if err == nil {
		t.Error("expected error for duplicate name")
	}
}

func TestAddKeepsPasswordOutOfOutput(t *testing.T) {
	e := newEnv(t, "")
	e.run(t, "add", "pg", "postgres://app:hunter2@db.example.com/shop")

	if got := e.run(t, "list"); strings.Contains(got, "hunter2") {
		t.Errorf("list leaks the password:\n%s", got)
	}
	cfg, err := e.app.Store.Config(mustID(t, e, "pg"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Password != "hunter2" {
		t.Errorf("password should be kept in the secret store, got %q", cfg.Password)
	}
}

func TestAddReadsURLFromStdin(t *testing.T) {
	e := newEnv(t, "")
	e.app.In = strings.NewReader(e.dbURL + "\n")

	e.run(t, "add", "local", "-")
	if got := e.run(t, "list"); !strings.Contains(got, "local") {
		t.Errorf("connection from stdin not saved:\n%s", got)
	}
}

func TestQueryTablesDescribe(t *testing.T) {
	e := newEnv(t, "")
	e.run(t, "add", "local", e.dbURL)

	e.run(t, "query", "local", "CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT NOT NULL)")
	e.run(t, "query", "local", "CREATE TABLE orders (id INTEGER PRIMARY KEY, user_id INTEGER REFERENCES users(id))")
	e.run(t, "query", "local", "INSERT INTO users (id, name) VALUES (1, 'ann'), (2, 'bob')")

	got := e.run(t, "query", "local", "SELECT id, name FROM users ORDER BY id")
	for _, want := range []string{"id", "name", "ann", "bob"} {
		if !strings.Contains(got, want) {
			t.Errorf("query output missing %q:\n%s", want, got)
		}
	}

	if got := e.run(t, "tables", "local"); !strings.Contains(got, "main.users") || !strings.Contains(got, "main.orders") {
		t.Errorf("tables output wrong:\n%s", got)
	}

	got = e.run(t, "describe", "local", "main.orders")
	if !strings.Contains(got, "user_id") || !strings.Contains(got, "main.users") {
		t.Errorf("describe should show the column and the foreign key target:\n%s", got)
	}
}

func TestQueryRowLimit(t *testing.T) {
	e := newEnv(t, "")
	e.run(t, "add", "local", e.dbURL)
	e.run(t, "query", "local", "CREATE TABLE t (n INTEGER)")
	e.run(t, "query", "local", "INSERT INTO t VALUES (1), (2), (3), (4), (5)")

	got := e.run(t, "query", "-n", "2", "local", "SELECT n FROM t ORDER BY n")
	if strings.Contains(got, "3") || !strings.Contains(got, "truncated") {
		t.Errorf("expected 2 rows and a truncation note:\n%s", got)
	}
}

func TestQueryNull(t *testing.T) {
	e := newEnv(t, "")
	e.run(t, "add", "local", e.dbURL)
	if got := e.run(t, "query", "local", "SELECT NULL AS x"); !strings.Contains(got, "NULL") {
		t.Errorf("NULL should be printed explicitly:\n%s", got)
	}
}

func TestUsageErrors(t *testing.T) {
	e := newEnv(t, "")
	for _, args := range [][]string{
		nil,
		{"bogus"},
		{"add", "only-name"},
		{"query", "local"},
		{"rm"},
	} {
		err := e.app.Run(context.Background(), args)
		if !errors.Is(err, cli.ErrUsage) {
			t.Errorf("Run(%v) = %v, want ErrUsage", args, err)
		}
	}
}

func TestUnknownConnection(t *testing.T) {
	e := newEnv(t, "")
	err := e.app.Run(context.Background(), []string{"tables", "nope"})
	if !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("got %v, want storage.ErrNotFound", err)
	}
}

func mustID(t *testing.T, e *env, name string) string {
	t.Helper()
	conns, err := e.app.Store.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range conns {
		if c.Name == name {
			return c.ID
		}
	}
	t.Fatalf("connection %q not found", name)
	return ""
}
