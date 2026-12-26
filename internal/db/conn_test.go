package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
)

func TestOpenUsesRegisteredDriver(t *testing.T) {
	const d = connstr.Driver(100)
	var gotCfg connstr.ConnConfig
	db.Register(d, func(ctx context.Context, cfg connstr.ConnConfig) (db.Conn, error) {
		gotCfg = cfg
		return &fakeConn{}, nil
	})

	cfg := connstr.ConnConfig{Driver: d, Host: "localhost"}
	conn, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if conn == nil {
		t.Fatal("conn is nil")
	}
	if gotCfg.Host != "localhost" {
		t.Errorf("opener got host %q, want localhost", gotCfg.Host)
	}
}

func TestOpenUnregisteredDriver(t *testing.T) {
	_, err := db.Open(context.Background(), connstr.ConnConfig{Driver: connstr.Driver(101)})
	if !errors.Is(err, db.ErrDriverNotRegistered) {
		t.Errorf("got %v, want ErrDriverNotRegistered", err)
	}
}

func TestOpenPropagatesOpenerError(t *testing.T) {
	const d = connstr.Driver(102)
	boom := errors.New("boom")
	db.Register(d, func(ctx context.Context, cfg connstr.ConnConfig) (db.Conn, error) {
		return nil, boom
	})

	_, err := db.Open(context.Background(), connstr.ConnConfig{Driver: d})
	if !errors.Is(err, boom) {
		t.Errorf("got %v, want wrapped boom", err)
	}
}

func TestRegisterDuplicatePanics(t *testing.T) {
	const d = connstr.Driver(103)
	opener := func(ctx context.Context, cfg connstr.ConnConfig) (db.Conn, error) { return nil, nil }
	db.Register(d, opener)

	defer func() {
		if recover() == nil {
			t.Error("expected panic on duplicate Register")
		}
	}()
	db.Register(d, opener)
}

type fakeConn struct{ db.Conn }
