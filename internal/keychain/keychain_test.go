package keychain_test

import (
	"errors"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/vlnguyen910/goble/internal/keychain"
)

func contract(t *testing.T, s keychain.SecretStore) {
	t.Helper()

	if _, err := s.Get("missing"); !errors.Is(err, keychain.ErrNotFound) {
		t.Errorf("Get missing: got %v, want ErrNotFound", err)
	}

	if err := s.Set("a", "one"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Get("a"); err != nil || got != "one" {
		t.Errorf("Get = %q, %v; want one", got, err)
	}

	if err := s.Set("a", "two"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get("a"); got != "two" {
		t.Errorf("Set should overwrite: got %q, want two", got)
	}

	if err := s.Delete("a"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("a"); !errors.Is(err, keychain.ErrNotFound) {
		t.Errorf("Get after Delete: got %v, want ErrNotFound", err)
	}

	if err := s.Delete("a"); err != nil {
		t.Errorf("Delete of missing secret should be a no-op, got %v", err)
	}
}

func TestMemory(t *testing.T) {
	contract(t, keychain.NewMemory())
}

func TestSystem(t *testing.T) {
	keyring.MockInit()
	s := keychain.NewSystem()
	contract(t, s)

	if err := s.Set("conn-1", "secret"); err != nil {
		t.Fatal(err)
	}
	if got, err := keyring.Get("goble", "conn-1"); err != nil || got != "secret" {
		t.Errorf("secret should be stored under service \"goble\": got %q, %v", got, err)
	}
}
