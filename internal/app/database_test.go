package app_test

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"github.com/vlnguyen910/goble/internal/app"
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
