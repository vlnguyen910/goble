package storage_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/keychain"
	"github.com/vlnguyen910/goble/internal/storage"
)

const password = "s3cret-pa55"

func newStore(t *testing.T) (*storage.Store, string, *keychain.Memory) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "goble", "connections.json")
	secrets := keychain.NewMemory()
	return storage.New(path, secrets), path, secrets
}

func pgConn(name string) storage.SavedConn {
	return storage.SavedConn{
		Name:     name,
		Driver:   "postgres",
		Host:     "db.example.com",
		Port:     5432,
		User:     "app",
		Database: "shop",
		Params:   map[string]string{"sslmode": "require"},
		Color:    "red",
		Env:      "production",
	}
}

func TestListEmptyWhenFileMissing(t *testing.T) {
	s, _, _ := newStore(t)
	got, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want empty", got)
	}
}

func TestSaveAssignsIDAndPersists(t *testing.T) {
	s, path, secrets := newStore(t)

	a, err := s.Save(pgConn("prod"), password)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Save(pgConn("staging"), password)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID == "" || a.ID == b.ID {
		t.Errorf("ids must be non-empty and unique: %q, %q", a.ID, b.ID)
	}

	reopened := storage.New(path, secrets)
	got, err := reopened.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "prod" || got[1].Name != "staging" {
		t.Errorf("got %+v, want prod then staging", got)
	}
	if got[0].Params["sslmode"] != "require" || got[0].Env != "production" || got[0].Color != "red" {
		t.Errorf("fields lost on round trip: %+v", got[0])
	}
}

func TestSaveExistingIDUpdates(t *testing.T) {
	s, _, _ := newStore(t)
	saved, err := s.Save(pgConn("prod"), password)
	if err != nil {
		t.Fatal(err)
	}

	saved.Name = "prod-renamed"
	if _, err := s.Save(saved, password); err != nil {
		t.Fatal(err)
	}

	got, _ := s.List()
	if len(got) != 1 || got[0].Name != "prod-renamed" {
		t.Errorf("got %+v, want a single renamed entry", got)
	}
}

func TestPasswordNeverWrittenToFile(t *testing.T) {
	s, path, secrets := newStore(t)
	saved, err := s.Save(pgConn("prod"), password)
	if err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), password) {
		t.Errorf("password found in %s", path)
	}
	if got, err := secrets.Get(saved.ID); err != nil || got != password {
		t.Errorf("keychain Get = %q, %v; want the password", got, err)
	}
}

func TestFilePermissionsAndNoLeftovers(t *testing.T) {
	s, path, _ := newStore(t)
	if _, err := s.Save(pgConn("prod"), password); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("file mode = %o, want 600", perm)
	}

	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("expected only connections.json, found %d entries", len(entries))
	}
}

func TestConfigFillsPassword(t *testing.T) {
	s, _, _ := newStore(t)
	saved, err := s.Save(pgConn("prod"), password)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := s.Config(saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := connstr.ConnConfig{
		Driver:   connstr.DriverPostgres,
		User:     "app",
		Password: password,
		Host:     "db.example.com",
		Port:     5432,
		Database: "shop",
		Params:   map[string]string{"sslmode": "require"},
	}
	if cfg.Driver != want.Driver || cfg.User != want.User || cfg.Password != want.Password ||
		cfg.Host != want.Host || cfg.Port != want.Port || cfg.Database != want.Database ||
		cfg.Params["sslmode"] != "require" {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestConfigWithoutPassword(t *testing.T) {
	s, _, _ := newStore(t)
	saved, err := s.Save(storage.SavedConn{Name: "local", Driver: "sqlite", Database: "/tmp/a.db"}, "")
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := s.Config(saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Password != "" || cfg.Driver != connstr.DriverSQLite {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestConfigUnknownID(t *testing.T) {
	s, _, _ := newStore(t)
	if _, err := s.Config("nope"); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("got %v, want ErrNotFound", err)
	}
}

func TestDeleteRemovesEntryAndSecret(t *testing.T) {
	s, _, secrets := newStore(t)
	saved, err := s.Save(pgConn("prod"), password)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.Delete(saved.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.List(); len(got) != 0 {
		t.Errorf("entry still listed: %+v", got)
	}
	if _, err := secrets.Get(saved.ID); !errors.Is(err, keychain.ErrNotFound) {
		t.Errorf("secret should be deleted, got %v", err)
	}
	if err := s.Delete(saved.ID); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("second delete: got %v, want ErrNotFound", err)
	}
}

func TestListCorruptFile(t *testing.T) {
	s, path, _ := newStore(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(); err == nil {
		t.Error("expected error for corrupt file")
	}
}

type failingSecrets struct{ keychain.SecretStore }

func (failingSecrets) Set(id, secret string) error { return errors.New("keychain unavailable") }

func TestSaveFailsWhenKeychainFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "connections.json")
	s := storage.New(path, failingSecrets{keychain.NewMemory()})

	if _, err := s.Save(pgConn("prod"), password); err == nil {
		t.Fatal("expected error")
	}
	if got, _ := s.List(); len(got) != 0 {
		t.Errorf("nothing should be saved when the secret cannot be stored: %+v", got)
	}
}

func TestFromConfigRoundTrip(t *testing.T) {
	s, _, _ := newStore(t)
	cfgs := []connstr.ConnConfig{
		{Driver: connstr.DriverPostgres, User: "u", Password: "p1", Host: "h", Port: 5432, Database: "d"},
		{Driver: connstr.DriverMySQL, User: "u", Password: "p2", Host: "h", Port: 3306, Database: "d"},
		{Driver: connstr.DriverSQLite, Database: "/tmp/x.db"},
	}
	for _, in := range cfgs {
		conn, pw := storage.FromConfig("name", in)
		if conn.ID != "" {
			t.Errorf("FromConfig must not assign an ID, got %q", conn.ID)
		}
		saved, err := s.Save(conn, pw)
		if err != nil {
			t.Fatal(err)
		}
		out, err := s.Config(saved.ID)
		if err != nil {
			t.Fatal(err)
		}
		if out.Driver != in.Driver || out.User != in.User || out.Password != in.Password ||
			out.Host != in.Host || out.Port != in.Port || out.Database != in.Database {
			t.Errorf("round trip mismatch:\n got %+v\nwant %+v", out, in)
		}
	}
}

func TestConcurrentSaves(t *testing.T) {
	s, _, _ := newStore(t)

	const n = 20
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Save(pgConn(fmt.Sprintf("conn-%d", i)), password); err != nil {
				t.Errorf("Save: %v", err)
			}
		}()
	}
	wg.Wait()

	got, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != n {
		t.Errorf("got %d connections, want %d (lost updates)", len(got), n)
	}
}

func TestAskPasswordIsNotStored(t *testing.T) {
	secrets := keychain.NewMemory()
	s := storage.New(filepath.Join(t.TempDir(), "connections.json"), secrets)

	c, err := s.Save(storage.SavedConn{Name: "pg", Driver: "postgres", Host: "localhost"}, "hunter2")
	if err != nil {
		t.Fatal(err)
	}
	c.AskPassword = true
	c, err = s.Save(c, "hunter2")
	if err != nil {
		t.Fatal(err)
	}

	if c.HasPassword {
		t.Error("HasPassword is set on a connection that asks for its password")
	}
	if _, err := secrets.Get(c.ID); !errors.Is(err, keychain.ErrNotFound) {
		t.Errorf("secret still in keychain: err = %v", err)
	}
	if _, err := s.Config(c.ID); !errors.Is(err, storage.ErrPasswordRequired) {
		t.Errorf("Config err = %v, want ErrPasswordRequired", err)
	}
}
