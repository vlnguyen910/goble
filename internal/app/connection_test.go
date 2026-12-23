package app_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/vlnguyen910/goble/internal/app"
	"github.com/vlnguyen910/goble/internal/storage"
)

func TestParseURL(t *testing.T) {
	e := newEnv(t)

	got, err := e.conns.ParseURL("postgres://app:hunter2@db.example.com:5433/shop?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	want := app.ConnForm{
		Driver:   "postgres",
		Host:     "db.example.com",
		Port:     5433,
		User:     "app",
		Password: "hunter2",
		Database: "shop",
		Params:   map[string]string{"sslmode": "disable"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseURL =\n%#v\nwant\n%#v", got, want)
	}
}

func TestParseURLInvalid(t *testing.T) {
	e := newEnv(t)

	if _, err := e.conns.ParseURL("redis://localhost"); err == nil {
		t.Error("expected error for unsupported scheme")
	}
}

func TestTest(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	if err := e.conns.Test(ctx, e.sqliteForm("ok")); err != nil {
		t.Errorf("valid form: %v", err)
	}

	bad := e.sqliteForm("bad")
	bad.Database = filepath.Join(e.dir, "no-such-dir", "x.db")
	if err := e.conns.Test(ctx, bad); err == nil {
		t.Error("expected error for unreachable database")
	}

	unknown := e.sqliteForm("unknown")
	unknown.Driver = "oracle"
	if err := e.conns.Test(ctx, unknown); err == nil {
		t.Error("expected error for unknown driver")
	}
}

func TestSaveAndList(t *testing.T) {
	e := newEnv(t)

	saved := e.saveSQLite(t, "local")
	if saved.ID == "" {
		t.Fatal("Save returned an empty ID")
	}

	list, err := e.conns.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Name != "local" || list[0].Driver != "sqlite" {
		t.Errorf("List = %+v", list)
	}
}

func TestSaveRequiresName(t *testing.T) {
	e := newEnv(t)

	if _, err := e.conns.Save(e.sqliteForm("")); err == nil {
		t.Error("expected error for empty name")
	}
}

func TestSaveStoresPasswordInKeychain(t *testing.T) {
	e := newEnv(t)

	f, err := e.conns.ParseURL("postgres://app:hunter2@db.example.com/shop")
	if err != nil {
		t.Fatal(err)
	}
	f.Name = "pg"
	saved, err := e.conns.Save(f)
	if err != nil {
		t.Fatal(err)
	}

	if got, _ := e.secrets.Get(saved.ID); got != "hunter2" {
		t.Errorf("keychain password = %q, want hunter2", got)
	}
}

func TestSaveUpdateKeepsPasswordWhenEmpty(t *testing.T) {
	e := newEnv(t)

	f, err := e.conns.ParseURL("postgres://app:hunter2@db.example.com/shop")
	if err != nil {
		t.Fatal(err)
	}
	f.Name = "pg"
	saved, err := e.conns.Save(f)
	if err != nil {
		t.Fatal(err)
	}

	f.ID = saved.ID
	f.Name = "pg renamed"
	f.Password = ""
	if _, err := e.conns.Save(f); err != nil {
		t.Fatal(err)
	}

	cfg, err := e.store.Config(saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Password != "hunter2" {
		t.Errorf("password after update = %q, want it kept", cfg.Password)
	}
}

func TestSaveUpdateClosesOpenConn(t *testing.T) {
	e := newEnv(t)
	saved := e.saveSQLite(t, "local")
	ctx := context.Background()

	old, err := e.sessions.Connect(ctx, saved.ID)
	if err != nil {
		t.Fatal(err)
	}

	f := e.sqliteForm("other")
	f.ID = saved.ID
	f.Name = "local"
	if _, err := e.conns.Save(f); err != nil {
		t.Fatal(err)
	}

	if err := old.Ping(ctx); err == nil {
		t.Error("conn opened with the old config is still open")
	}
	fresh, err := e.sessions.Connect(ctx, saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh == old {
		t.Error("sessions still return the conn opened with the old config")
	}
}

func TestDelete(t *testing.T) {
	e := newEnv(t)
	saved := e.saveSQLite(t, "local")
	ctx := context.Background()

	open, err := e.sessions.Connect(ctx, saved.ID)
	if err != nil {
		t.Fatal(err)
	}

	if err := e.conns.Delete(saved.ID); err != nil {
		t.Fatal(err)
	}

	if err := open.Ping(ctx); err == nil {
		t.Error("conn still open after Delete")
	}
	list, err := e.conns.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Errorf("List after Delete = %+v", list)
	}
	if _, err := e.sessions.Connect(ctx, saved.ID); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("Connect after Delete: err = %v, want storage.ErrNotFound", err)
	}
}

func TestDeleteUnknownID(t *testing.T) {
	e := newEnv(t)

	err := e.conns.Delete("missing")
	if !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("err = %v, want storage.ErrNotFound", err)
	}
}
