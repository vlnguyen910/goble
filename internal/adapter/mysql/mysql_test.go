//go:build integration

package mysql_test

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	tcmysql "github.com/testcontainers/testcontainers-go/modules/mysql"

	"github.com/vlnguyen910/goble/internal/adapter/adaptertest"
	"github.com/vlnguyen910/goble/internal/adapter/mysql"
	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
)

var testCfg connstr.ConnConfig

func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	ctx := context.Background()
	ctr, err := tcmysql.Run(ctx, "mysql:8.4",
		tcmysql.WithDatabase("goble"),
		tcmysql.WithUsername("goble"),
		tcmysql.WithPassword("secret"),
	)
	if ctr != nil {
		defer testcontainers.TerminateContainer(ctr)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "start mysql container (is Docker running?): %v\n", err)
		return 1
	}

	host, err := ctr.Host(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	port, err := ctr.MappedPort(ctx, "3306/tcp")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	p, _ := strconv.Atoi(port.Port())
	testCfg = connstr.ConnConfig{
		Driver:   connstr.DriverMySQL,
		User:     "goble",
		Password: "secret",
		Host:     host,
		Port:     p,
		Database: "goble",
	}
	return m.Run()
}

func TestContract(t *testing.T) {
	conn, err := mysql.Open(context.Background(), testCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	adaptertest.Run(t, conn, "goble")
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
	_, err := mysql.Open(context.Background(), cfg)
	if got := db.Kind(err); got != db.ErrAuthFailed {
		t.Errorf("Kind(%v) = %v, want %v", err, got, db.ErrAuthFailed)
	}
}

func TestOpenUnknownDatabase(t *testing.T) {
	cfg := testCfg
	cfg.Database = "missing"
	_, err := mysql.Open(context.Background(), cfg)
	// MySQL hides whether a database exists from users without global privileges.
	if got := db.Kind(err); got != db.ErrPermissionDenied {
		t.Errorf("Kind(%v) = %v, want %v", err, got, db.ErrPermissionDenied)
	}
}

func TestOpenUnreachable(t *testing.T) {
	cfg := testCfg
	cfg.Host, cfg.Port = "127.0.0.1", 1
	_, err := mysql.Open(context.Background(), cfg)
	if got := db.Kind(err); got != db.ErrUnreachable {
		t.Errorf("Kind(%v) = %v, want %v", err, got, db.ErrUnreachable)
	}
}
