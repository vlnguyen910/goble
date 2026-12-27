package db

import (
	"errors"
	"slices"
	"testing"
)

func ptr(s string) *string { return &s }

func TestBuildChange(t *testing.T) {
	users := []Column{{Name: "id", Type: "integer", IsPK: true}, {Name: "name", Type: "text"}, {Name: "note", Type: "text"}}
	accounts := []Column{{Name: "tenant", Type: "int", IsPK: true}, {Name: "id", Type: "int", IsPK: true}, {Name: "label", Type: "varchar"}}

	tests := []struct {
		name    string
		d       Dialect
		table   string
		cols    []Column
		change  Change
		sql     string
		preview string
		args    []any
	}{
		{
			name:    "update postgres",
			d:       DialectPostgres,
			table:   "users",
			cols:    users,
			change:  Change{Kind: ChangeUpdate, Key: map[string]string{"id": "7"}, Values: map[string]*string{"note": nil, "name": ptr("O'Hara")}},
			sql:     `UPDATE "public"."users" SET "name" = $1, "note" = NULL WHERE "id" = $2`,
			preview: `UPDATE "public"."users" SET "name" = 'O''Hara', "note" = NULL WHERE "id" = 7`,
			args:    []any{"O'Hara", "7"},
		},
		{
			name:    "update mysql escapes backslash in preview",
			d:       DialectMySQL,
			table:   "users",
			cols:    users,
			change:  Change{Kind: ChangeUpdate, Key: map[string]string{"id": "abc"}, Values: map[string]*string{"name": ptr(`a\b`)}},
			sql:     "UPDATE `public`.`users` SET `name` = ? WHERE `id` = ?",
			preview: "UPDATE `public`.`users` SET `name` = 'a\\\\b' WHERE `id` = 'abc'",
			args:    []any{`a\b`, "abc"},
		},
		{
			name:    "delete composite key",
			d:       DialectSQLite,
			table:   "accounts",
			cols:    accounts,
			change:  Change{Kind: ChangeDelete, Key: map[string]string{"id": "1", "tenant": "2"}},
			sql:     `DELETE FROM "public"."accounts" WHERE "tenant" = ? AND "id" = ?`,
			preview: `DELETE FROM "public"."accounts" WHERE "tenant" = 2 AND "id" = 1`,
			args:    []any{"2", "1"},
		},
		{
			name:    "insert",
			d:       DialectPostgres,
			table:   "users",
			cols:    users,
			change:  Change{Kind: ChangeInsert, Values: map[string]*string{"note": nil, "name": ptr("an")}},
			sql:     `INSERT INTO "public"."users" ("name", "note") VALUES ($1, NULL)`,
			preview: `INSERT INTO "public"."users" ("name", "note") VALUES ('an', NULL)`,
			args:    []any{"an"},
		},
		{
			name:    "insert defaults",
			d:       DialectPostgres,
			table:   "users",
			cols:    users,
			change:  Change{Kind: ChangeInsert},
			sql:     `INSERT INTO "public"."users" DEFAULT VALUES`,
			preview: `INSERT INTO "public"."users" DEFAULT VALUES`,
		},
		{
			name:    "insert defaults mysql",
			d:       DialectMySQL,
			table:   "users",
			cols:    users,
			change:  Change{Kind: ChangeInsert},
			sql:     "INSERT INTO `public`.`users` () VALUES ()",
			preview: "INSERT INTO `public`.`users` () VALUES ()",
		},
		{
			name:    "copy leaves the primary key to the database",
			d:       DialectPostgres,
			table:   "users",
			cols:    users,
			change:  Change{Kind: ChangeCopy, Key: map[string]string{"id": "7"}, Values: map[string]*string{"name": ptr("an")}},
			sql:     `INSERT INTO "public"."users" ("name", "note") SELECT $1, "note" FROM "public"."users" WHERE "id" = $2`,
			preview: `INSERT INTO "public"."users" ("name", "note") SELECT 'an', "note" FROM "public"."users" WHERE "id" = 7`,
			args:    []any{"an", "7"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st, err := tt.d.BuildChange("public", tt.table, tt.change, tt.cols)
			if err != nil {
				t.Fatal(err)
			}
			if st.SQL != tt.sql {
				t.Errorf("SQL\n got %s\nwant %s", st.SQL, tt.sql)
			}
			if st.Preview != tt.preview {
				t.Errorf("Preview\n got %s\nwant %s", st.Preview, tt.preview)
			}
			if !slices.Equal(st.Args, tt.args) {
				t.Errorf("Args = %v, want %v", st.Args, tt.args)
			}
		})
	}
}

func TestBuildChangeRejectsInvalidInput(t *testing.T) {
	users := []Column{{Name: "id", IsPK: true}, {Name: "name"}}
	key := map[string]string{"id": "1"}
	tests := []struct {
		name   string
		cols   []Column
		change Change
		is     error
	}{
		{"no primary key", []Column{{Name: "id"}}, Change{Kind: ChangeDelete, Key: key}, ErrNoPrimaryKey},
		{"unknown column", users, Change{Kind: ChangeUpdate, Key: key, Values: map[string]*string{"nope": ptr("x")}}, ErrUnknownColumn},
		{"empty update", users, Change{Kind: ChangeUpdate, Key: key}, nil},
		{"missing key", users, Change{Kind: ChangeDelete}, nil},
		{"wrong key column", users, Change{Kind: ChangeDelete, Key: map[string]string{"name": "x"}}, nil},
		{"extra key column", users, Change{Kind: ChangeDelete, Key: map[string]string{"id": "1", "name": "x"}}, nil},
		{"unknown kind", users, Change{Kind: "upsert", Key: key}, nil},
		{"insert with key", users, Change{Kind: ChangeInsert, Key: key}, nil},
		{"insert unknown column", users, Change{Kind: ChangeInsert, Values: map[string]*string{"nope": ptr("x")}}, ErrUnknownColumn},
		{"copy without key", users, Change{Kind: ChangeCopy}, nil},
		{"copy with nothing to copy", []Column{{Name: "id", IsPK: true}}, Change{Kind: ChangeCopy, Key: key}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := DialectPostgres.BuildChange("public", "users", tt.change, tt.cols)
			if err == nil {
				t.Fatal("expected an error")
			}
			if tt.is != nil && !errors.Is(err, tt.is) {
				t.Errorf("err = %v, want %v", err, tt.is)
			}
		})
	}
}
