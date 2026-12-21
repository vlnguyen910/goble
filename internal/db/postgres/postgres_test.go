package postgres_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
	"github.com/vlnguyen910/goble/internal/db/dbtest"
	"github.com/vlnguyen910/goble/internal/db/postgres"
)

func startPostgres(t *testing.T) connstr.ConnConfig {
	t.Helper()
	ctx := context.Background()
	ctr, err := tcpostgres.Run(ctx, "postgres:17-alpine",
		tcpostgres.WithDatabase("goble"),
		tcpostgres.WithUsername("goble"),
		tcpostgres.WithPassword("secret"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("5432/tcp")),
	)
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Skipf("cannot start postgres container: %v", err)
	}
	host, err := ctr.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := ctr.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := strconv.Atoi(port.Port())
	return connstr.ConnConfig{
		Driver:   connstr.DriverPostgres,
		User:     "goble",
		Password: "secret",
		Host:     host,
		Port:     p,
		Database: "goble",
		Params:   map[string]string{"sslmode": "disable"},
	}
}

func TestContract(t *testing.T) {
	cfg := startPostgres(t)
	conn, err := postgres.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	dbtest.Run(t, conn, "public", "$1")
}

func TestRegistered(t *testing.T) {
	cfg := startPostgres(t)
	conn, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
}

func TestOpenWrongPassword(t *testing.T) {
	cfg := startPostgres(t)
	cfg.Password = "wrong"
	if _, err := postgres.Open(context.Background(), cfg); err == nil {
		t.Error("expected authentication error")
	}
}
