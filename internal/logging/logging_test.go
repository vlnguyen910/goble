package logging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenRotatesLargeFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "goble.log")
	if err := os.WriteFile(path, make([]byte, maxFileSize), 0o600); err != nil {
		t.Fatal(err)
	}
	logs, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	logs.App.Info("hello")
	if err := logs.Close(); err != nil {
		t.Fatal(err)
	}

	if info, err := os.Stat(path + ".1"); err != nil || info.Size() != maxFileSize {
		t.Fatalf("old log not rotated: %v", err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"msg":"hello"`) {
		t.Errorf("new log = %q", b)
	}
}

func TestOpenRejectsBadLevel(t *testing.T) {
	t.Setenv(levelEnv, "loud")
	if _, err := Open(filepath.Join(t.TempDir(), "goble.log")); err == nil {
		t.Error("expected an error for an unknown level")
	}
}

func TestWailsLoggerSkipsCallErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "goble.log")
	logs, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	logs.Wails.Error("Binding call failed: Bound method returned an error: boom")
	logs.Wails.Error("something else")
	if err := logs.Close(); err != nil {
		t.Fatal(err)
	}

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); strings.Contains(got, "boom") || !strings.Contains(got, "something else") {
		t.Errorf("log = %q", got)
	}
}
