package mysql_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	tcmysql "github.com/testcontainers/testcontainers-go/modules/mysql"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
	"github.com/vlnguyen910/goble/internal/db/dbtest"
	"github.com/vlnguyen910/goble/internal/db/mysql"
)

func startMySQL(t *testing.T) connstr.ConnConfig {
	t.Helper()
	ctx := context.Background()
	ctr, err := tcmysql.Run(ctx, "mysql:8.4",
		tcmysql.WithDatabase("goble"),
		tcmysql.WithUsername("goble"),
		tcmysql.WithPassword("secret"),
	)
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Skipf("cannot start mysql container: %v", err)
	}
	host, err := ctr.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := ctr.MappedPort(ctx, "3306/tcp")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := strconv.Atoi(port.Port())
	return connstr.ConnConfig{
		Driver:   connstr.DriverMySQL,
		User:     "goble",
		Password: "secret",
		Host:     host,
		Port:     p,
		Database: "goble",
	}
}

func TestContract(t *testing.T) {
	cfg := startMySQL(t)
	conn, err := mysql.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	dbtest.Run(t, conn, "goble", "?")
}

func TestRegistered(t *testing.T) {
	cfg := startMySQL(t)
	conn, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
}

func TestOpenWrongPassword(t *testing.T) {
	cfg := startMySQL(t)
	cfg.Password = "wrong"
	if _, err := mysql.Open(context.Background(), cfg); err == nil {
		t.Error("expected authentication error")
	}
}
