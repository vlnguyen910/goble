package app_test

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/vlnguyen910/goble/internal/app"
	"github.com/vlnguyen910/goble/internal/db"
)

func (e *env) seed(t *testing.T) string {
	t.Helper()
	c := e.saveSQLite(t, "shop")
	ctx := context.Background()
	for _, q := range []string{
		"CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT NOT NULL, avatar BLOB)",
		"INSERT INTO users (id, name, avatar) VALUES (1, 'an', x'0102'), (2, 'binh', NULL), (3, 'chi', NULL), (4, 'dung', NULL), (5, 'em', NULL)",
	} {
		if _, err := e.dbs.Query(ctx, c.ID, q, 0); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	return c.ID
}

func TestSchemasAndTables(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()

	schemas, err := e.dbs.Schemas(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(schemas, "main") {
		t.Errorf("Schemas = %v, want it to contain main", schemas)
	}

	tables, err := e.dbs.Tables(ctx, id, "main")
	if err != nil {
		t.Fatal(err)
	}
	if len(tables) != 1 || tables[0].Name != "users" {
		t.Errorf("Tables = %+v", tables)
	}
}

func TestColumns(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)

	cols, err := e.dbs.Columns(context.Background(), id, "main", "users")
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

func TestQueryLimit(t *testing.T) {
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
		res, err := e.dbs.Query(ctx, id, "SELECT id FROM users ORDER BY id", tt.limit)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Rows) != tt.rows || res.Truncated != tt.truncated {
			t.Errorf("limit %d: got %d rows, truncated=%v; want %d rows, truncated=%v",
				tt.limit, len(res.Rows), res.Truncated, tt.rows, tt.truncated)
		}
	}
}

func TestQueryCells(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)

	res, err := e.dbs.Query(context.Background(), id, "SELECT id, name, avatar FROM users WHERE id <= 2 ORDER BY id", 0)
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

func TestQueryEmptyResultIsNotNil(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)

	res, err := e.dbs.Query(context.Background(), id, "SELECT id FROM users WHERE id > 100", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Rows == nil {
		t.Error("Rows is nil; the frontend would receive null instead of []")
	}
}

func TestQueryErrors(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()

	if _, err := e.dbs.Query(ctx, id, "SELECT * FROM nope", 0); err == nil {
		t.Error("expected error for invalid SQL")
	}
	if _, err := e.dbs.Query(ctx, "missing", "SELECT 1", 0); err == nil {
		t.Error("expected error for unknown connection")
	}
}

func TestBrowse(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()

	page, err := e.dbs.Browse(ctx, id, db.Browse{Schema: "main", Table: "users", Limit: 2, Offset: 2})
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

	page, err = e.dbs.Browse(ctx, id, db.Browse{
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

func TestBrowseForeignKeys(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()
	if _, err := e.dbs.Query(ctx, id, "CREATE TABLE posts (id INTEGER PRIMARY KEY, user_id INTEGER REFERENCES users(id))", 0); err != nil {
		t.Fatal(err)
	}

	page, err := e.dbs.Browse(ctx, id, db.Browse{Schema: "main", Table: "posts"})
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

func TestBrowseErrors(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	ctx := context.Background()

	if _, err := e.dbs.Browse(ctx, id, db.Browse{Schema: "main", Table: "nope"}); !errors.Is(err, app.ErrTableNotFound) {
		t.Errorf("unknown table: got %v, want ErrTableNotFound", err)
	}
	_, err := e.dbs.Browse(ctx, id, db.Browse{Schema: "main", Table: "users", Sort: &db.Sort{Column: "nope"}})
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

func (e *env) seedRefs(t *testing.T) string {
	t.Helper()
	id := e.seed(t)
	for _, q := range []string{
		"CREATE TABLE posts (id INTEGER PRIMARY KEY, user_id INTEGER REFERENCES users(id), editor_id INTEGER REFERENCES users(id))",
		"INSERT INTO posts VALUES (1, 1, 2), (2, 1, NULL), (3, 2, 1)",
		"CREATE TABLE staff (id INTEGER PRIMARY KEY, manager_id INTEGER REFERENCES staff(id))",
		"INSERT INTO staff VALUES (1, NULL), (2, 1), (3, 1)",
		"CREATE TABLE accounts (tenant INTEGER, id INTEGER, PRIMARY KEY (tenant, id))",
		"CREATE TABLE invoices (id INTEGER PRIMARY KEY, tenant INTEGER, account INTEGER, FOREIGN KEY (tenant, account) REFERENCES accounts(tenant, id))",
		"INSERT INTO accounts VALUES (1, 1), (2, 1)",
		"INSERT INTO invoices VALUES (1, 1, 1), (2, 2, 1), (3, 2, 1)",
	} {
		if _, err := e.dbs.Query(context.Background(), id, q, 0); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	return id
}

func TestRow(t *testing.T) {
	e := newEnv(t)
	id := e.seedRefs(t)
	ctx := context.Background()

	page, err := e.dbs.Row(ctx, id, "main", "users", map[string]string{"id": "2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 1 || page.Rows[0][1] != "binh" {
		t.Errorf("Row(users 2) = %v", page.Rows)
	}

	page, err = e.dbs.Row(ctx, id, "main", "accounts", map[string]string{"tenant": "2", "id": "1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 1 || page.Rows[0][0] != "2" {
		t.Errorf("Row(accounts 2,1) = %v", page.Rows)
	}

	page, err = e.dbs.Row(ctx, id, "main", "users", map[string]string{"id": "99"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Rows) != 0 {
		t.Errorf("missing row: got %v", page.Rows)
	}

	if _, err := e.dbs.Row(ctx, id, "main", "users", nil); err == nil {
		t.Error("Row without a key should fail")
	}
	if _, err := e.dbs.Row(ctx, id, "main", "users", map[string]string{"nope": "1"}); !errors.Is(err, db.ErrUnknownColumn) {
		t.Errorf("unknown key column: got %v", err)
	}
}

func TestReferences(t *testing.T) {
	e := newEnv(t)
	id := e.seedRefs(t)
	ctx := context.Background()

	counts := func(schema, table string, row map[string]string) map[string]int64 {
		t.Helper()
		refs, err := e.dbs.References(ctx, id, schema, table, row)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]int64{}
		for _, r := range refs {
			out[r.Reference.Table+"."+strings.Join(r.Reference.Columns, ",")] = r.Count
		}
		return out
	}

	got := counts("main", "users", map[string]string{"id": "1", "name": "an"})
	if want := map[string]int64{"posts.user_id": 2, "posts.editor_id": 1}; !maps.Equal(got, want) {
		t.Errorf("users 1: got %v, want %v", got, want)
	}

	got = counts("main", "staff", map[string]string{"id": "1"})
	if want := map[string]int64{"staff.manager_id": 2}; !maps.Equal(got, want) {
		t.Errorf("self reference: got %v, want %v", got, want)
	}

	got = counts("main", "accounts", map[string]string{"tenant": "2", "id": "1"})
	if want := map[string]int64{"invoices.tenant,account": 2}; !maps.Equal(got, want) {
		t.Errorf("composite: got %v, want %v", got, want)
	}

	got = counts("main", "users", map[string]string{"name": "an"})
	if want := map[string]int64{"posts.user_id": 0, "posts.editor_id": 0}; !maps.Equal(got, want) {
		t.Errorf("missing key value should count 0: got %v", got)
	}

	refs, err := e.dbs.References(ctx, id, "main", "posts", map[string]string{"id": "1"})
	if err != nil || refs == nil || len(refs) != 0 {
		t.Errorf("no references: got %v, %v; want empty slice", refs, err)
	}
}
