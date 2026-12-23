package app_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/vlnguyen910/goble/internal/db"
	"github.com/vlnguyen910/goble/internal/storage"
)

func TestSessionsReusesConn(t *testing.T) {
	e := newEnv(t)
	c := e.saveSQLite(t, "local")
	ctx := context.Background()

	first, err := e.sessions.Connect(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	second, err := e.sessions.Connect(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Error("Connect opened a second conn instead of reusing the cached one")
	}
}

func TestSessionsConcurrentConnectOpensOnce(t *testing.T) {
	e := newEnv(t)
	c := e.saveSQLite(t, "local")

	const n = 10
	got := make([]db.Conn, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			conn, err := e.sessions.Connect(context.Background(), c.ID)
			if err != nil {
				t.Error(err)
				return
			}
			got[i] = conn
		})
	}
	wg.Wait()

	for i := 1; i < n; i++ {
		if got[i] != got[0] {
			t.Fatalf("goroutine %d got a different conn", i)
		}
	}
}

func TestSessionsConnectUnknownID(t *testing.T) {
	e := newEnv(t)

	_, err := e.sessions.Connect(context.Background(), "missing")
	if !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("err = %v, want storage.ErrNotFound", err)
	}
}

func TestSessionsDisconnectThenConnectReopens(t *testing.T) {
	e := newEnv(t)
	c := e.saveSQLite(t, "local")
	ctx := context.Background()

	first, err := e.sessions.Connect(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.sessions.Disconnect(c.ID); err != nil {
		t.Fatal(err)
	}
	if err := first.Ping(ctx); err == nil {
		t.Error("closed conn still answers Ping")
	}

	second, err := e.sessions.Connect(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if second == first {
		t.Error("Connect returned the closed conn")
	}
	if err := second.Ping(ctx); err != nil {
		t.Errorf("reopened conn: %v", err)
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
	ctx := context.Background()

	var opened []db.Conn
	for _, name := range []string{"a", "b"} {
		c := e.saveSQLite(t, name)
		conn, err := e.sessions.Connect(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		opened = append(opened, conn)
	}

	if err := e.sessions.DisconnectAll(); err != nil {
		t.Fatal(err)
	}
	for i, conn := range opened {
		if err := conn.Ping(ctx); err == nil {
			t.Errorf("conn %d still open after DisconnectAll", i)
		}
	}
}
