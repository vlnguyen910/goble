package sqlite_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/vlnguyen910/goble/internal/adapter/adaptertest"
	"github.com/vlnguyen910/goble/internal/adapter/sqlite"
	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
)

func TestContract(t *testing.T) {
	cfg := connstr.ConnConfig{
		Driver:   connstr.DriverSQLite,
		Database: filepath.Join(t.TempDir(), "test.db"),
	}
	conn, err := sqlite.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	adaptertest.Run(t, conn, "main")
}

func TestRegistered(t *testing.T) {
	cfg := connstr.ConnConfig{
		Driver:   connstr.DriverSQLite,
		Database: filepath.Join(t.TempDir(), "test.db"),
	}
	conn, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
}

func TestOpenMissingFile(t *testing.T) {
	cfg := connstr.ConnConfig{
		Driver:   connstr.DriverSQLite,
		Database: filepath.Join(t.TempDir(), "no", "such", "dir", "test.db"),
	}
	if _, err := sqlite.Open(context.Background(), cfg); err == nil {
		t.Error("expected error for unreachable database file")
	}
}
