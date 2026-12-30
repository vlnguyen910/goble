package app_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/vlnguyen910/goble/internal/app"
	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
)

func TestSessionsGetNeverOpens(t *testing.T) {
	e := newEnv(t)
	saved := e.saveSQLite(t, "local")

	if _, err := e.sessions.Get(saved.ID); !errors.Is(err, app.ErrNotConnected) {
		t.Errorf("Get before Connect: err = %v, want ErrNotConnected", err)
	}
}

func TestSessionsRequestAfterDisconnect(t *testing.T) {
	e := newEnv(t)
	id, conn := e.connectSQLite(t, "local")
	ctx := context.Background()

	if err := e.sessions.Disconnect(id); err != nil {
		t.Fatal(err)
	}
	if err := conn.Ping(ctx); err == nil {
		t.Error("closed conn still answers Ping")
	}
	if _, err := e.dbs.ListSchemas(ctx, id); !errors.Is(err, app.ErrNotConnected) {
		t.Errorf("late request: err = %v, want ErrNotConnected", err)
	}
}

func TestSessionsConcurrentConnectKeepsOne(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	var mu sync.Mutex
	var opened []db.Conn
	orig := openPostgres
	openPostgres = func(ctx context.Context, _ connstr.ConnConfig) (db.Conn, error) {
		conn, err := db.Open(ctx, connstr.ConnConfig{Driver: connstr.DriverSQLite, Database: e.sqliteForm("local").Database})
		mu.Lock()
		defer mu.Unlock()
		opened = append(opened, conn)
		return conn, err
	}
	t.Cleanup(func() { openPostgres = orig })

	const n = 10
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			if err := e.sessions.Connect(ctx, "id", connstr.ConnConfig{Driver: connstr.DriverPostgres}, false); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	current, err := e.sessions.Get("id")
	if err != nil {
		t.Fatal(err)
	}
	if len(opened) != n {
		t.Fatalf("opened %d conns, want %d", len(opened), n)
	}
	for i, conn := range opened {
		if alive := conn.Ping(ctx) == nil; alive != (conn == current) {
			t.Errorf("conn %d: alive = %t, current = %t", i, alive, conn == current)
		}
	}
}

func TestSessionsDisconnectNotConnected(t *testing.T) {
	e := newEnv(t)

	if err := e.sessions.Disconnect("never-opened"); err != nil {
		t.Errorf("Disconnect of an id that was never connected: %v", err)
	}
}

func TestSessionsDisconnectAll(t *testing.T) {
	e := newEnv(t)

	var opened []db.Conn
	for _, name := range []string{"a", "b"} {
		_, conn := e.connectSQLite(t, name)
		opened = append(opened, conn)
	}

	if err := e.sessions.DisconnectAll(); err != nil {
		t.Fatal(err)
	}
	for i, conn := range opened {
		if err := conn.Ping(context.Background()); err == nil {
			t.Errorf("conn %d still open after DisconnectAll", i)
		}
	}
}
