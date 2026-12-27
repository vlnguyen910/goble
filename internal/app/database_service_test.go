package app_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/vlnguyen910/goble/internal/app"
	"github.com/vlnguyen910/goble/internal/db"
	"github.com/vlnguyen910/goble/internal/storage"
)

func (e *env) seed(t *testing.T) string {
	t.Helper()
	c := e.saveSQLite(t, "shop")
	ctx := context.Background()
	for _, q := range []string{
		"CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT NOT NULL, avatar BLOB)",
		"INSERT INTO users (id, name, avatar) VALUES (1, 'an', x'0102'), (2, 'binh', NULL), (3, 'chi', NULL), (4, 'dung', NULL), (5, 'em', NULL)",
	} {
		if _, err := e.dbs.RunQuery(ctx, c.ID, q, 0); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	return c.ID
}

func TestListSchemasAndTables(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()

	schemas, err := e.dbs.ListSchemas(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(schemas, "main") {
		t.Errorf("Schemas = %v, want it to contain main", schemas)
	}

	tables, err := e.dbs.ListTables(ctx, id, "main")
	if err != nil {
		t.Fatal(err)
	}
	if len(tables) != 1 || tables[0].Name != "users" {
		t.Errorf("Tables = %+v", tables)
	}
}

func TestListColumns(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)

	cols, err := e.dbs.ListColumns(context.Background(), id, "main", "users")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, c := range cols {
		names = append(names, c.Name)
	}
	if !reflect.DeepEqual(names, []string{"id", "name", "avatar"}) {
		t.Errorf("column names = %v", names)
	}
	if !cols[0].IsPK {
		t.Error("id is not marked as primary key")
	}
}

func TestRunQueryLimit(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()

	tests := []struct {
		limit     int
		rows      int
		truncated bool
	}{
		{limit: 3, rows: 3, truncated: true},
		{limit: 5, rows: 5, truncated: false},
		{limit: 10, rows: 5, truncated: false},
		{limit: 0, rows: 5, truncated: false},
		{limit: -1, rows: 5, truncated: false},
	}
	for _, tt := range tests {
		res, err := e.dbs.RunQuery(ctx, id, "SELECT id FROM users ORDER BY id", tt.limit)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Rows) != tt.rows || res.Truncated != tt.truncated {
			t.Errorf("limit %d: got %d rows, truncated=%v; want %d rows, truncated=%v",
				tt.limit, len(res.Rows), res.Truncated, tt.rows, tt.truncated)
		}
	}
}

func TestRunQueryCells(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)

	res, err := e.dbs.RunQuery(context.Background(), id, "SELECT id, name, avatar FROM users WHERE id <= 2 ORDER BY id", 0)
	if err != nil {
		t.Fatal(err)
	}

	if len(res.Columns) != 3 || res.Columns[1].Name != "name" {
		t.Errorf("Columns = %+v", res.Columns)
	}
	want := [][]any{
		{"1", "an", app.Binary{Kind: "binary", Size: 2}},
		{"2", "binh", nil},
	}
	if !reflect.DeepEqual(res.Rows, want) {
		t.Errorf("Rows = %#v, want %#v", res.Rows, want)
	}
}

func TestRunQueryEmptyResultIsNotNil(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)

	res, err := e.dbs.RunQuery(context.Background(), id, "SELECT id FROM users WHERE id > 100", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Rows == nil {
		t.Error("Rows is nil; the frontend would receive null instead of []")
	}
}

func TestRunQueryErrors(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()

	if _, err := e.dbs.RunQuery(ctx, id, "SELECT * FROM nope", 0); err == nil {
		t.Error("expected error for invalid SQL")
	}
	if _, err := e.dbs.RunQuery(ctx, "missing", "SELECT 1", 0); err == nil {
		t.Error("expected error for unknown connection")
	}
}

func TestFetchTablePage(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()

	page, err := e.dbs.FetchTablePage(ctx, id, db.Browse{Schema: "main", Table: "users", Limit: 2, Offset: 2})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 5 {
		t.Errorf("Total = %d, want 5", page.Total)
	}
	if got := names(page.Rows); !slices.Equal(got, []string{"chi", "dung"}) {
		t.Errorf("rows = %v, want [chi dung]", got)
	}
	if !page.Columns[0].IsPK || page.Columns[0].Type == "" {
		t.Errorf("columns should carry table metadata: %+v", page.Columns[0])
	}
	if page.ForeignKeys == nil {
		t.Error("ForeignKeys should be an empty slice, not nil")
	}

	page, err = e.dbs.FetchTablePage(ctx, id, db.Browse{
		Schema: "main", Table: "users",
		Filters: []db.Filter{{Column: "name", Op: db.OpContains, Value: "N"}},
		Sort:    &db.Sort{Column: "name", Desc: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := names(page.Rows); !slices.Equal(got, []string{"dung", "binh", "an"}) || page.Total != 3 {
		t.Errorf("filtered rows = %v (total %d), want [dung binh an] (3)", got, page.Total)
	}
}

func TestFetchTablePageForeignKeys(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()
	if _, err := e.dbs.RunQuery(ctx, id, "CREATE TABLE posts (id INTEGER PRIMARY KEY, user_id INTEGER REFERENCES users(id))", 0); err != nil {
		t.Fatal(err)
	}

	page, err := e.dbs.FetchTablePage(ctx, id, db.Browse{Schema: "main", Table: "posts"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.ForeignKeys) != 1 || page.ForeignKeys[0].RefTable != "users" {
		t.Errorf("ForeignKeys = %+v", page.ForeignKeys)
	}
	if page.Rows == nil || page.Total != 0 {
		t.Errorf("empty table: rows %v, total %d", page.Rows, page.Total)
	}
}

func TestFetchTablePageErrors(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()

	if _, err := e.dbs.FetchTablePage(ctx, id, db.Browse{Schema: "main", Table: "nope"}); !errors.Is(err, app.ErrTableNotFound) {
		t.Errorf("unknown table: got %v, want ErrTableNotFound", err)
	}
	_, err := e.dbs.FetchTablePage(ctx, id, db.Browse{Schema: "main", Table: "users", Sort: &db.Sort{Column: "nope"}})
	if !errors.Is(err, db.ErrUnknownColumn) {
		t.Errorf("unknown column: got %v, want ErrUnknownColumn", err)
	}
}

func names(rows [][]any) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r[1].(string))
	}
	return out
}

func (e *env) seedAccounts(t *testing.T) string {
	t.Helper()
	id := e.seed(t)
	for _, q := range []string{
		"CREATE TABLE accounts (tenant INTEGER, id INTEGER, PRIMARY KEY (tenant, id))",
		"INSERT INTO accounts VALUES (1, 1), (2, 1)",
	} {
		if _, err := e.dbs.RunQuery(context.Background(), id, q, 0); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	return id
}

func TestFindRowByKey(t *testing.T) {
	e := newEnv(t)
	id := e.seedAccounts(t)
	ctx := context.Background()

	page, err := e.dbs.FindRowByKey(ctx, id, "main", "users", map[string]string{"id": "2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 1 || page.Rows[0][1] != "binh" {
		t.Errorf("Row(users 2) = %v", page.Rows)
	}

	page, err = e.dbs.FindRowByKey(ctx, id, "main", "accounts", map[string]string{"tenant": "2", "id": "1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 1 || page.Rows[0][0] != "2" {
		t.Errorf("Row(accounts 2,1) = %v", page.Rows)
	}

	page, err = e.dbs.FindRowByKey(ctx, id, "main", "users", map[string]string{"id": "99"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 0 {
		t.Errorf("missing row: got %v", page.Rows)
	}

	if _, err := e.dbs.FindRowByKey(ctx, id, "main", "users", nil); err == nil {
		t.Error("Row without a key should fail")
	}
	if _, err := e.dbs.FindRowByKey(ctx, id, "main", "users", map[string]string{"nope": "1"}); !errors.Is(err, db.ErrUnknownColumn) {
		t.Errorf("unknown key column: got %v", err)
	}
}

func strp(s string) *string { return &s }

func TestPreviewChanges(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)

	got, err := e.dbs.PreviewChanges(context.Background(), id, "main", "users", []db.Change{
		{Kind: db.ChangeUpdate, Key: map[string]string{"id": "1"}, Values: map[string]*string{"name": strp("anh")}},
		{Kind: db.ChangeDelete, Key: map[string]string{"id": "2"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`UPDATE "main"."users" SET "name" = 'anh' WHERE "id" = 1;`,
		`DELETE FROM "main"."users" WHERE "id" = 2;`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("PreviewChanges =\n%q\nwant\n%q", got, want)
	}
}

func TestApplyChanges(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()

	n, err := e.dbs.ApplyChanges(ctx, id, "main", "users", []db.Change{
		{Kind: db.ChangeUpdate, Key: map[string]string{"id": "1"}, Values: map[string]*string{"name": strp("anh")}},
		{Kind: db.ChangeUpdate, Key: map[string]string{"id": "3"}, Values: map[string]*string{"avatar": nil}},
		{Kind: db.ChangeDelete, Key: map[string]string{"id": "2"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("ApplyChanges affected %d rows, want 3", n)
	}
	res, err := e.dbs.RunQuery(ctx, id, "SELECT name FROM users ORDER BY id", 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range res.Rows {
		got = append(got, r[0].(string))
	}
	if want := []string{"anh", "chi", "dung", "em"}; !slices.Equal(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
}

func TestApplyChangesRollsBackOnFailure(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()

	tests := []struct {
		name string
		last db.Change
		is   error
	}{
		{"missing row", db.Change{Kind: db.ChangeDelete, Key: map[string]string{"id": "99"}}, app.ErrRowNotMatched},
		{"constraint", db.Change{Kind: db.ChangeUpdate, Key: map[string]string{"id": "2"}, Values: map[string]*string{"name": nil}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := e.dbs.ApplyChanges(ctx, id, "main", "users", []db.Change{
				{Kind: db.ChangeUpdate, Key: map[string]string{"id": "1"}, Values: map[string]*string{"name": strp("changed")}},
				tt.last,
			})
			if err == nil {
				t.Fatal("expected an error")
			}
			if tt.is != nil && !errors.Is(err, tt.is) {
				t.Errorf("err = %v, want %v", err, tt.is)
			}
			page, err := e.dbs.FindRowByKey(ctx, id, "main", "users", map[string]string{"id": "1"})
			if err != nil {
				t.Fatal(err)
			}
			if page.Rows[0][1] != "an" {
				t.Errorf("first change was not rolled back: name = %v", page.Rows[0][1])
			}
		})
	}

	if _, err := e.dbs.ApplyChanges(ctx, id, "main", "users", nil); err == nil {
		t.Error("ApplyChanges without changes should fail")
	}
	if _, err := e.dbs.ApplyChanges(ctx, id, "main", "nope", []db.Change{{Kind: db.ChangeDelete, Key: map[string]string{"id": "1"}}}); !errors.Is(err, app.ErrTableNotFound) {
		t.Errorf("unknown table: got %v", err)
	}
}

func TestApplyChangesInsertAndCopy(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()

	n, err := e.dbs.ApplyChanges(ctx, id, "main", "users", []db.Change{
		{Kind: db.ChangeCopy, Key: map[string]string{"id": "1"}},
		{Kind: db.ChangeInsert, Values: map[string]*string{"name": strp("moi")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("affected %d rows, want 2", n)
	}
	res, err := e.dbs.RunQuery(ctx, id, "SELECT name, hex(avatar) FROM users WHERE id > 5 ORDER BY id", 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := [][]any{{"an", "0102"}, {"moi", ""}}; !reflect.DeepEqual(res.Rows, want) {
		t.Errorf("rows = %v, want %v", res.Rows, want)
	}

	_, err = e.dbs.ApplyChanges(ctx, id, "main", "users", []db.Change{{Kind: db.ChangeCopy, Key: map[string]string{"id": "99"}}})
	if !errors.Is(err, app.ErrRowNotMatched) {
		t.Errorf("copy of a missing row: got %v, want ErrRowNotMatched", err)
	}
}

func TestProductionIsReadOnlyUntilAllowed(t *testing.T) {
	ctx := context.Background()
	rename := []db.Change{{Kind: db.ChangeUpdate, Key: map[string]string{"id": "1"}, Values: map[string]*string{"name": strp("x")}}}

	connect := map[string]func(*env, app.ConnForm) error{
		"from form": func(e *env, f app.ConnForm) error {
			_, err := e.conns.Connect(ctx, f)
			return err
		},
		"from store": func(e *env, f app.ConnForm) error {
			_, err := e.sessions.Connect(ctx, f.ID)
			return err
		},
	}
	for name, open := range connect {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			form := e.sqliteForm("shop")
			form.ID = e.seed(t)
			form.Env = storage.EnvProduction
			if _, err := e.conns.Save(form); err != nil {
				t.Fatal(err)
			}
			if err := open(e, form); err != nil {
				t.Fatal(err)
			}

			if _, err := e.dbs.ApplyChanges(ctx, form.ID, "main", "users", rename); !errors.Is(err, app.ErrReadOnly) {
				t.Errorf("ApplyChanges: got %v, want ErrReadOnly", err)
			}
			if _, err := e.dbs.RunQuery(ctx, form.ID, "DELETE FROM users", 0); err == nil {
				t.Error("RunQuery should reject a write")
			}
			if _, err := e.dbs.RunQuery(ctx, form.ID, "SELECT * FROM users", 0); err != nil {
				t.Errorf("RunQuery read: %v", err)
			}

			if err := e.conns.SetReadOnly(form.ID, false); err != nil {
				t.Fatal(err)
			}
			if _, err := e.dbs.ApplyChanges(ctx, form.ID, "main", "users", rename); err != nil {
				t.Errorf("ApplyChanges after allowing writes: %v", err)
			}

			if _, err := e.conns.Connect(ctx, form); err != nil {
				t.Fatal(err)
			}
			if !e.sessions.ReadOnly(form.ID) {
				t.Error("reconnecting should make production read-only again")
			}
		})
	}
}
