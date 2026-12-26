package db_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/vlnguyen910/goble/internal/db"
)

var browseColumns = []db.Column{
	{Name: "id", IsPK: true},
	{Name: "name"},
	{Name: `we"ird`},
}

func TestBuildBrowse(t *testing.T) {
	tests := []struct {
		name      string
		d         db.Dialect
		b         db.Browse
		wantRows  string
		wantCount string
		wantArgs  []any
	}{
		{
			name:      "default orders by primary key",
			d:         db.DialectPostgres,
			b:         db.Browse{Schema: "public", Table: "users", Limit: 100},
			wantRows:  `SELECT * FROM "public"."users" ORDER BY "id" ASC LIMIT 100 OFFSET 0`,
			wantCount: `SELECT COUNT(*) FROM "public"."users"`,
		},
		{
			name: "equals uses a bind parameter",
			d:    db.DialectPostgres,
			b: db.Browse{Schema: "public", Table: "users", Limit: 50, Offset: 100,
				Filters: []db.Filter{{Column: "name", Op: db.OpEq, Value: "ann' OR 1=1"}}},
			wantRows:  `SELECT * FROM "public"."users" WHERE "name" = $1 ORDER BY "id" ASC LIMIT 50 OFFSET 100`,
			wantCount: `SELECT COUNT(*) FROM "public"."users" WHERE "name" = $1`,
			wantArgs:  []any{"ann' OR 1=1"},
		},
		{
			name: "contains escapes wildcards",
			d:    db.DialectMySQL,
			b: db.Browse{Schema: "shop", Table: "users", Limit: 10,
				Filters: []db.Filter{{Column: "name", Op: db.OpContains, Value: "50%_!"}}},
			wantRows:  "SELECT * FROM `shop`.`users` WHERE LOWER(CAST(`name` AS CHAR)) LIKE LOWER(?) ESCAPE '!' ORDER BY `id` ASC LIMIT 10 OFFSET 0",
			wantCount: "SELECT COUNT(*) FROM `shop`.`users` WHERE LOWER(CAST(`name` AS CHAR)) LIKE LOWER(?) ESCAPE '!'",
			wantArgs:  []any{"%50!%!_!!%"},
		},
		{
			name: "null needs no argument",
			d:    db.DialectSQLite,
			b: db.Browse{Schema: "main", Table: "users", Limit: 10,
				Filters: []db.Filter{{Column: `we"ird`, Op: db.OpNull}}},
			wantRows:  `SELECT * FROM "main"."users" WHERE "we""ird" IS NULL ORDER BY "id" ASC LIMIT 10 OFFSET 0`,
			wantCount: `SELECT COUNT(*) FROM "main"."users" WHERE "we""ird" IS NULL`,
		},
		{
			name: "filters are joined with AND and numbered in order",
			d:    db.DialectPostgres,
			b: db.Browse{Schema: "public", Table: "users", Limit: 10,
				Filters: []db.Filter{
					{Column: "name", Op: db.OpNotNull},
					{Column: "id", Op: db.OpGt, Value: "5"},
					{Column: "name", Op: db.OpContains, Value: "a"},
				}},
			wantRows:  `SELECT * FROM "public"."users" WHERE "name" IS NOT NULL AND "id" > $1 AND LOWER(CAST("name" AS TEXT)) LIKE LOWER($2) ESCAPE '!' ORDER BY "id" ASC LIMIT 10 OFFSET 0`,
			wantCount: `SELECT COUNT(*) FROM "public"."users" WHERE "name" IS NOT NULL AND "id" > $1 AND LOWER(CAST("name" AS TEXT)) LIKE LOWER($2) ESCAPE '!'`,
			wantArgs:  []any{"5", "%a%"},
		},
		{
			name: "sort comes before the primary key tiebreak",
			d:    db.DialectSQLite,
			b: db.Browse{Schema: "main", Table: "users", Limit: 10,
				Sort: &db.Sort{Column: "name", Desc: true}},
			wantRows:  `SELECT * FROM "main"."users" ORDER BY "name" DESC, "id" ASC LIMIT 10 OFFSET 0`,
			wantCount: `SELECT COUNT(*) FROM "main"."users"`,
		},
		{
			name: "sorting by the primary key is not repeated",
			d:    db.DialectSQLite,
			b: db.Browse{Schema: "main", Table: "users", Limit: 10,
				Sort: &db.Sort{Column: "id", Desc: true}},
			wantRows:  `SELECT * FROM "main"."users" ORDER BY "id" DESC LIMIT 10 OFFSET 0`,
			wantCount: `SELECT COUNT(*) FROM "main"."users"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.BuildBrowse(tt.b, browseColumns)
			if err != nil {
				t.Fatal(err)
			}
			if got.Rows != tt.wantRows {
				t.Errorf("Rows:\n got %s\nwant %s", got.Rows, tt.wantRows)
			}
			if got.Count != tt.wantCount {
				t.Errorf("Count:\n got %s\nwant %s", got.Count, tt.wantCount)
			}
			if !slices.Equal(got.Args, tt.wantArgs) {
				t.Errorf("Args = %v, want %v", got.Args, tt.wantArgs)
			}
		})
	}
}

func TestBuildBrowseRejectsUnknownInput(t *testing.T) {
	d := db.DialectPostgres
	cases := map[string]db.Browse{
		"filter column": {Filters: []db.Filter{{Column: "nope", Op: db.OpEq}}},
		"sort column":   {Sort: &db.Sort{Column: `id" DESC; DROP TABLE users; --`}},
	}
	for name, b := range cases {
		if _, err := d.BuildBrowse(b, browseColumns); !errors.Is(err, db.ErrUnknownColumn) {
			t.Errorf("%s: got %v, want ErrUnknownColumn", name, err)
		}
	}
	if _, err := d.BuildBrowse(db.Browse{Filters: []db.Filter{{Column: "name", Op: "like"}}}, browseColumns); err == nil {
		t.Error("unknown operator should fail")
	}
}

func TestIdent(t *testing.T) {
	tests := []struct {
		d    db.Dialect
		in   []string
		want string
	}{
		{db.DialectPostgres, []string{"public", "users"}, `"public"."users"`},
		{db.DialectSQLite, []string{`a"b`}, `"a""b"`},
		{db.DialectMySQL, []string{"shop", "a`b"}, "`shop`.`a``b`"},
	}
	for _, tt := range tests {
		if got := tt.d.Ident(tt.in...); got != tt.want {
			t.Errorf("Ident(%q) = %s, want %s", tt.in, got, tt.want)
		}
	}
}
