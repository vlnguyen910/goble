package keychain_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/vlnguyen910/goble/internal/keychain"
)

func writeMachineID(t *testing.T, dir, id string) string {
	t.Helper()
	path := filepath.Join(dir, "machine-id-"+id)
	if err := os.WriteFile(path, []byte(id+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func newFile(t *testing.T) (*keychain.EncryptedFile, string, string) {
	t.Helper()
	dir := t.TempDir()
	machineID := writeMachineID(t, dir, "4c1e8a0f2b7d4e9a8c3f6b1d2e5a7c90")
	path := filepath.Join(dir, "goble", "secrets.enc")
	f, err := keychain.NewEncryptedFile(path, machineID)
	if err != nil {
		t.Fatal(err)
	}
	return f, path, machineID
}

func TestEncryptedFile(t *testing.T) {
	f, _, _ := newFile(t)
	contract(t, f)
}

func TestEncryptedFilePersistsAcrossInstances(t *testing.T) {
	f, path, machineID := newFile(t)
	if err := f.Set("conn-1", "hunter2"); err != nil {
		t.Fatal(err)
	}

	reopened, err := keychain.NewEncryptedFile(path, machineID)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := reopened.Get("conn-1"); err != nil || got != "hunter2" {
		t.Errorf("Get = %q, %v; want hunter2", got, err)
	}
}

func TestEncryptedFileIsEncryptedAndPrivate(t *testing.T) {
	f, path, _ := newFile(t)
	if err := f.Set("conn-1", "hunter2"); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "hunter2") || strings.Contains(string(raw), "conn-1") {
		t.Errorf("file leaks plaintext: %s", raw)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("perm = %o, want 600", perm)
	}
}

func TestEncryptedFileOtherMachineCannotRead(t *testing.T) {
	f, path, _ := newFile(t)
	if err := f.Set("conn-1", "hunter2"); err != nil {
		t.Fatal(err)
	}

	other := writeMachineID(t, t.TempDir(), "99999999999999999999999999999999")
	g, err := keychain.NewEncryptedFile(path, other)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.Get("conn-1"); !errors.Is(err, keychain.ErrUnreadable) {
		t.Fatalf("Get = %v, want ErrUnreadable", err)
	}

	if err := g.Set("conn-2", "new"); err != nil {
		t.Fatalf("Set should start a fresh file, got %v", err)
	}
	if got, err := g.Get("conn-2"); err != nil || got != "new" {
		t.Errorf("Get = %q, %v; want new", got, err)
	}
}

func TestEncryptedFileTampered(t *testing.T) {
	f, path, _ := newFile(t)
	if err := f.Set("conn-1", "hunter2"); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	i := strings.Index(string(raw), `"data":"`) + len(`"data":"`)
	if raw[i] == 'A' {
		raw[i] = 'B'
	} else {
		raw[i] = 'A'
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := f.Get("conn-1"); !errors.Is(err, keychain.ErrUnreadable) {
		t.Errorf("Get = %v, want ErrUnreadable", err)
	}
}

func TestEncryptedFileCorruptJSON(t *testing.T) {
	dir := t.TempDir()
	machineID := writeMachineID(t, dir, "4c1e8a0f2b7d4e9a8c3f6b1d2e5a7c90")
	path := filepath.Join(dir, "secrets.enc")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	f, err := keychain.NewEncryptedFile(path, machineID)
	if err != nil {
		t.Fatalf("NewFile should not fail on a corrupt file, got %v", err)
	}
	if _, err := f.Get("a"); !errors.Is(err, keychain.ErrUnreadable) {
		t.Errorf("Get = %v, want ErrUnreadable", err)
	}
}

func TestEncryptedFileMissingMachineID(t *testing.T) {
	dir := t.TempDir()
	if _, err := keychain.NewEncryptedFile(filepath.Join(dir, "secrets.enc"), filepath.Join(dir, "nope")); err == nil {
		t.Error("NewFile should fail without a machine id")
	}

	empty := filepath.Join(dir, "empty")
	if err := os.WriteFile(empty, []byte("\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := keychain.NewEncryptedFile(filepath.Join(dir, "secrets.enc"), empty); err == nil {
		t.Error("NewFile should fail with an empty machine id")
	}
}

func TestEncryptedFileConcurrentSet(t *testing.T) {
	f, _, _ := newFile(t)

	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			if err := f.Set(fmt.Sprint("conn-", i), fmt.Sprint("pw-", i)); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	for i := range 20 {
		if got, err := f.Get(fmt.Sprint("conn-", i)); err != nil || got != fmt.Sprint("pw-", i) {
			t.Errorf("conn-%d: got %q, %v", i, got, err)
		}
	}
}

func TestDetect(t *testing.T) {
	dir := t.TempDir()
	machineID := writeMachineID(t, dir, "4c1e8a0f2b7d4e9a8c3f6b1d2e5a7c90")
	path := filepath.Join(dir, "secrets.enc")

	keyring.MockInit()
	s, err := keychain.Detect(path, machineID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.(keychain.OSKeyring); !ok {
		t.Errorf("working keychain: got %T, want System", s)
	}

	keyring.MockInitWithError(errors.New("The name is not activatable"))
	s, err = keychain.Detect(path, machineID)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set("conn-1", "pw"); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.(*keychain.EncryptedFile); !ok {
		t.Errorf("no keychain: got %T, want *File", s)
	}

	keyring.MockInit()
	s, err = keychain.Detect(path, machineID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.(*keychain.EncryptedFile); !ok {
		t.Errorf("existing secrets file should win: got %T, want *File", s)
	}
}
