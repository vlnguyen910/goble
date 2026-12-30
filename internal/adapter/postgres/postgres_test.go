//go:build integration

package postgres_test

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/vlnguyen910/goble/internal/adapter/adaptertest"
	"github.com/vlnguyen910/goble/internal/adapter/postgres"
	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
)

var testCfg connstr.ConnConfig

func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	ctx := context.Background()
	ctr, err := tcpostgres.Run(ctx, "postgres:17-alpine",
		tcpostgres.WithDatabase("goble"),
		tcpostgres.WithUsername("goble"),
		tcpostgres.WithPassword("secret"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("5432/tcp")),
	)
	if ctr != nil {
		defer testcontainers.TerminateContainer(ctr)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "start postgres container (is Docker running?): %v\n", err)
		return 1
	}

	host, err := ctr.Host(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	port, err := ctr.MappedPort(ctx, "5432/tcp")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	p, _ := strconv.Atoi(port.Port())
	testCfg = connstr.ConnConfig{
		Driver:   connstr.DriverPostgres,
		User:     "goble",
		Password: "secret",
		Host:     host,
		Port:     p,
		Database: "goble",
		Params:   map[string]string{"sslmode": "disable"},
	}
	return m.Run()
}

func TestContract(t *testing.T) {
	conn, err := postgres.Open(context.Background(), testCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	adaptertest.Run(t, conn, "public")
}

func TestRegistered(t *testing.T) {
	conn, err := db.Open(context.Background(), testCfg)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
}

func TestOpenWrongPassword(t *testing.T) {
	cfg := testCfg
	cfg.Password = "wrong"
	_, err := postgres.Open(context.Background(), cfg)
	if got := db.Kind(err); got != db.ErrAuthFailed {
		t.Errorf("Kind(%v) = %v, want %v", err, got, db.ErrAuthFailed)
	}
}

func TestOpenUnknownDatabase(t *testing.T) {
	cfg := testCfg
	cfg.Database = "missing"
	_, err := postgres.Open(context.Background(), cfg)
	if got := db.Kind(err); got != db.ErrDatabaseNotFound {
		t.Errorf("Kind(%v) = %v, want %v", err, got, db.ErrDatabaseNotFound)
	}
}

func TestOpenUnreachable(t *testing.T) {
	cfg := testCfg
	cfg.Host, cfg.Port = "127.0.0.1", 1
	_, err := postgres.Open(context.Background(), cfg)
	if got := db.Kind(err); got != db.ErrUnreachable {
		t.Errorf("Kind(%v) = %v, want %v", err, got, db.ErrUnreachable)
	}
}
