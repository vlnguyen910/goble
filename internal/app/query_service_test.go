package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vlnguyen910/goble/internal/app"
	"github.com/vlnguyen910/goble/internal/storage"
)

func TestRunScript(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()

	res, err := e.queries.RunScript(ctx, id, "a", "SELECT id FROM users; DELETE FROM users WHERE id > 3; SELECT nope; SELECT 1", app.RunOptions{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Statements) != 3 {
		t.Fatalf("got %d results, want 3 (stop at the first error)", len(res.Statements))
	}
	sel, del, bad := res.Statements[0], res.Statements[1], res.Statements[2]
	if len(sel.Rows) != 2 || !sel.Truncated {
		t.Errorf("select: %d rows, truncated = %v", len(sel.Rows), sel.Truncated)
	}
	if del.Affected == nil || *del.Affected != 2 {
		t.Errorf("delete affected = %v, want 2", del.Affected)
	}
	if bad.Error == "" || res.InTx || res.TxLost {
		t.Errorf("error = %q, in tx = %v, lost = %v", bad.Error, res.InTx, res.TxLost)
	}

	if _, err := e.queries.RunScript(ctx, id, "a", " -- nothing", app.RunOptions{}); !errors.Is(err, app.ErrEmptyScript) {
		t.Errorf("empty script: got %v", err)
	}
}

func (e *env) countUsers(t *testing.T, id string) string {
	t.Helper()
	res, err := e.runQuery(context.Background(), id, "SELECT COUNT(*) FROM users", 0)
	if err != nil {
		t.Fatal(err)
	}
	return res.Rows[0][0].(string)
}

func TestManualTransaction(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()
	manual := app.RunOptions{Manual: true}

	remove := func(tab, user string) {
		t.Helper()
		res, err := e.queries.RunScript(ctx, id, tab, "DELETE FROM users WHERE id = "+user, manual)
		if err != nil || res.Statements[0].Error != "" {
			t.Fatalf("delete: %v %+v", err, res)
		}
		if !res.InTx {
			t.Fatal("manual mode should leave a transaction open")
		}
	}

	remove("a", "1")
	if got := e.countUsers(t, id); got != "5" {
		t.Errorf("uncommitted delete is visible: %s", got)
	}
	if err := e.queries.Rollback(ctx, id, "a"); err != nil {
		t.Fatal(err)
	}
	if err := e.queries.Commit(ctx, id, "a"); !errors.Is(err, app.ErrNoTransaction) {
		t.Errorf("commit after rollback: got %v", err)
	}
	remove("a", "1")
	if err := e.queries.Commit(ctx, id, "a"); err != nil {
		t.Fatal(err)
	}
	if got := e.countUsers(t, id); got != "4" {
		t.Errorf("after commit: %s users, want 4", got)
	}

	remove("b", "2")
	if err := e.queries.CloseTab(id, "b"); err != nil {
		t.Fatal(err)
	}
	if got := e.countUsers(t, id); got != "4" {
		t.Errorf("closing a tab should roll back: %s users, want 4", got)
	}

	res, err := e.queries.RunScript(ctx, id, "c", "DELETE FROM users; COMMIT; DELETE FROM users", manual)
	if err != nil {
		t.Fatal(err)
	}
	if !res.InTx {
		t.Error("a statement after a typed COMMIT should open a new transaction")
	}
}

func TestDisconnectStopsRunningQuery(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	done := make(chan app.ScriptResult, 1)
	go func() {
		res, _ := e.queries.RunScript(context.Background(), id, "a",
			"WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n) SELECT COUNT(*) FROM n", app.RunOptions{})
		done <- res
	}()
	time.Sleep(100 * time.Millisecond)
	if err := e.sessions.Disconnect(id); err != nil {
		t.Error(err)
	}
	select {
	case res := <-done:
		if len(res.Statements) == 1 && res.Statements[0].Error == "" {
			t.Error("the endless query finished without an error")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("query still running after Disconnect")
	}
}

func TestExport(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()
	path := filepath.Join(e.dir, "out")
	sql := `SELECT id, name || ', "x"' AS name, avatar, 1.5 AS name FROM users WHERE id <= 2 ORDER BY id;`

	read := func(format app.ExportFormat) string {
		t.Helper()
		n, err := e.queries.Export(ctx, id, sql, format, path)
		if err != nil || n != 2 {
			t.Fatalf("Export = %d, %v", n, err)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if got, want := read(app.ExportCSV), "id,name,avatar,name\n1,\"an, \"\"x\"\"\",0102,1.5\n2,\"binh, \"\"x\"\"\",,1.5\n"; got != want {
		t.Errorf("csv =\n%s\nwant\n%s", got, want)
	}
	got := read(app.ExportJSON)
	if !json.Valid([]byte(got)) || !strings.Contains(got, `{"id":1,"name":"an, \"x\"","avatar":"0102","name_2":1.5}`) {
		t.Errorf("json = %s", got)
	}

	for name, bad := range map[string]string{
		"write":    "DELETE FROM users RETURNING id",
		"two":      "SELECT 1; SELECT 2",
		"mid-read": "SELECT abs(-9223372036854775807 - (id > 1)) FROM users",
	} {
		if _, err := e.queries.Export(ctx, id, bad, app.ExportCSV, path); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if b, _ := os.ReadFile(path); string(b) != got {
		t.Error("a failed export should leave the previous file alone")
	}
	if left, _ := filepath.Glob(path + "-*"); len(left) != 0 {
		t.Errorf("temporary files left behind: %v", left)
	}
	if got := e.countUsers(t, id); got != "5" {
		t.Errorf("export deleted rows: %s left", got)
	}
}

func TestSavedQueries(t *testing.T) {
	e := newEnv(t)
	id := e.saveSQLite(t, "shop").ID
	other := e.saveSQLite(t, "other").ID

	q, err := e.queries.SaveQuery(storage.SavedQuery{ConnID: id, Name: " top ", SQL: "SELECT 1"})
	if err != nil {
		t.Fatal(err)
	}
	if q.ID == "" || q.Name != "top" || q.UpdatedAt.IsZero() {
		t.Errorf("saved = %+v", q)
	}
	if _, err := e.queries.SaveQuery(storage.SavedQuery{ConnID: other, Name: "x", SQL: "SELECT 2"}); err != nil {
		t.Fatal(err)
	}
	q.SQL = "SELECT 3"
	if _, err := e.queries.SaveQuery(q); err != nil {
		t.Fatal(err)
	}
	list, err := e.queries.ListSaved(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].SQL != "SELECT 3" {
		t.Errorf("list = %+v", list)
	}

	if _, err := e.queries.SaveQuery(storage.SavedQuery{ConnID: id, SQL: "x"}); !errors.Is(err, app.ErrNameRequired) {
		t.Errorf("no name: got %v", err)
	}
	if _, err := e.queries.SaveQuery(storage.SavedQuery{ConnID: "unsaved-1", Name: "x"}); !errors.Is(err, app.ErrUnsavedConn) {
		t.Errorf("unsaved connection: got %v", err)
	}

	if err := e.conns.Delete(id); err != nil {
		t.Fatal(err)
	}
	if list, _ := e.queries.ListSaved(id); len(list) != 0 {
		t.Errorf("queries survive their connection: %+v", list)
	}
	if list, _ := e.queries.ListSaved(other); len(list) != 1 {
		t.Errorf("deleting a connection removed another one's queries: %+v", list)
	}
}

func TestCancelRunKeepsSessionUsable(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()
	time.AfterFunc(100*time.Millisecond, func() { e.queries.CancelRun(id, "a") })
	res, err := e.queries.RunScript(ctx, id, "a",
		"WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n) SELECT COUNT(*) FROM n", app.RunOptions{Manual: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Statements[0].Error == "" {
		t.Error("cancelled statement reported no error")
	}
	if res, err = e.queries.RunScript(ctx, id, "a", "SELECT 1", app.RunOptions{}); err != nil || res.Statements[0].Error != "" {
		t.Errorf("tab is unusable after a cancel: %v %+v", err, res)
	}
}
