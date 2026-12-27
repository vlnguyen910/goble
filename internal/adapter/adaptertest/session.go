package adaptertest

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/vlnguyen910/goble/internal/db"
)

func openSession(t *testing.T, conn db.Conn, opts db.SessionOptions) db.Session {
	t.Helper()
	s, err := conn.Session(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func run(ctx context.Context, s db.Session, sql string) (int, error) {
	rows, err := s.Query(ctx, sql)
	if err != nil {
		return 0, err
	}
	n := 0
	for rows.Next() {
		n++
	}
	return n, errors.Join(rows.Err(), rows.Close())
}

func mustRun(t *testing.T, s db.Session, sql string) {
	t.Helper()
	if _, err := run(context.Background(), s, sql); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func runSession(t *testing.T, conn db.Conn) {
	ctx := context.Background()
	s := openSession(t, conn, db.SessionOptions{MaxRows: 100})
	qty := func() string {
		return fmt.Sprint(queryAll(t, conn, "SELECT qty FROM items WHERE id = 1", nil)[0][0])
	}

	mustRun(t, s, "UPDATE items SET qty = 4 WHERE id IN (1, 20)")
	if n, err := s.Affected(ctx); err != nil || n != 2 {
		t.Errorf("Affected = %d, %v; want 2", n, err)
	}
	if s.InTx(ctx) {
		t.Error("InTx before Begin")
	}

	if err := s.Begin(ctx); err != nil {
		t.Fatal(err)
	}
	mustRun(t, s, "UPDATE items SET qty = 7 WHERE id = 1")
	if !s.InTx(ctx) {
		t.Error("not InTx after Begin")
	}
	if got := qty(); got != "4" {
		t.Errorf("uncommitted change is visible outside: qty = %s", got)
	}
	if err := s.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if got := qty(); got != "4" || s.InTx(ctx) {
		t.Errorf("after rollback: qty = %s, InTx = %v", got, s.InTx(ctx))
	}

	mustRun(t, s, "BEGIN")
	if !s.InTx(ctx) {
		t.Error("typed BEGIN is not tracked")
	}
	mustRun(t, s, "UPDATE items SET qty = 7 WHERE id = 1")
	if err := s.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if got := qty(); got != "7" || s.InTx(ctx) {
		t.Errorf("after commit: qty = %s, InTx = %v", got, s.InTx(ctx))
	}
	mustRun(t, s, "UPDATE items SET qty = 4 WHERE id = 1")

	abandoned, err := conn.Session(ctx, db.SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	mustRun(t, abandoned, "BEGIN")
	mustRun(t, abandoned, "UPDATE items SET qty = 9 WHERE id = 1")
	if err := abandoned.Close(); err != nil {
		t.Fatal(err)
	}
	mustRun(t, s, "UPDATE items SET label = 'x' WHERE id = 1")
	if got := qty(); got != "4" {
		t.Errorf("closing a session should roll back: qty = %s", got)
	}
}

func runReadOnly(t *testing.T, conn db.Conn) {
	ctx := context.Background()
	s := openSession(t, conn, db.SessionOptions{ReadOnly: true})
	for i, sql := range []string{
		"DELETE FROM items",
		"UPDATE items SET qty = 0",
		"CREATE TABLE sneaky_auto (id INTEGER)",
	} {
		if n, err := run(ctx, s, "SELECT id FROM users"); err != nil || n != 2 {
			t.Fatalf("read %d: %d rows, %v", i, n, err)
		}
		if _, err := run(ctx, s, sql); err == nil {
			t.Errorf("%s: should be rejected", sql)
		}
	}
	if err := s.Begin(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := run(ctx, s, "CREATE TABLE sneaky_tx (id INTEGER)"); err == nil {
		t.Error("DDL in a read-only transaction should be rejected")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	queryAll(t, conn, "UPDATE items SET label = 'rw' WHERE id = 1", nil)
	if got := queryAll(t, conn, "SELECT label, qty FROM items WHERE id = 1", nil); fmt.Sprint(got) != "[[rw 4]]" {
		t.Errorf("row = %v, want [[rw 4]]", got)
	}
}

func runCancel(t *testing.T, conn db.Conn) {
	s := openSession(t, conn, db.SessionOptions{MaxRows: 5})
	endless := "WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 900000000) SELECT COUNT(*) FROM n"
	if conn.Dialect() == db.DialectMySQL {
		endless = "SELECT SLEEP(30)"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	if n, err := run(ctx, s, endless); err == nil && conn.Dialect() != db.DialectMySQL {
		t.Errorf("cancelled query returned %d rows without an error", n)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("cancel took %v", took)
	}

	s = openSession(t, conn, db.SessionOptions{MaxRows: 5})
	many := "SELECT a.id FROM users a, users b, users c, users d, users e, users f"
	start = time.Now()
	for range 3 {
		rows, err := s.Query(context.Background(), many)
		if err != nil {
			t.Fatal(err)
		}
		if !rows.Next() {
			t.Fatal(rows.Err())
		}
		if err := rows.Close(); err != nil {
			t.Errorf("closing unread rows: %v", err)
		}
		if err := s.Ping(context.Background()); err != nil {
			t.Fatalf("session is unusable after closing early: %v", err)
		}
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("closing early took %v", took)
	}
}
