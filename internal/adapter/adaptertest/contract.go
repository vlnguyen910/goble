package adaptertest

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/vlnguyen910/goble/internal/db"
)

var ddl = []string{
	`CREATE TABLE users (
		id INTEGER PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		status VARCHAR(20) DEFAULT 'new')`,
	`CREATE TABLE orders (
		id INTEGER PRIMARY KEY,
		user_id INTEGER,
		CONSTRAINT orders_user_fk FOREIGN KEY (user_id) REFERENCES users(id))`,
	`CREATE TABLE accounts (
		tenant_id INTEGER NOT NULL,
		id INTEGER NOT NULL,
		PRIMARY KEY (tenant_id, id))`,
	`CREATE TABLE invoices (
		id INTEGER PRIMARY KEY,
		tenant_id INTEGER,
		account_id INTEGER,
		CONSTRAINT invoices_account_fk FOREIGN KEY (tenant_id, account_id) REFERENCES accounts(tenant_id, id))`,
	`CREATE TABLE items (
		id INTEGER PRIMARY KEY,
		qty INTEGER DEFAULT 1,
		label VARCHAR(5),
		doubled INTEGER GENERATED ALWAYS AS (qty * 2) STORED)`,
	`INSERT INTO items (id, qty, label) VALUES (1, 4, 'abc')`,
	`INSERT INTO users (id, name) VALUES (1, 'ann'), (2, 'bob')`,
}

func Run(t *testing.T, conn db.Conn, schema string) {
	t.Helper()
	ctx := context.Background()

	for _, stmt := range ddl {
		rows, err := conn.Query(ctx, stmt)
		if err != nil {
			t.Fatalf("setup %q: %v", stmt, err)
		}
		if err := rows.Close(); err != nil {
			t.Fatalf("setup %q: %v", stmt, err)
		}
	}

	t.Run("Ping", func(t *testing.T) {
		if err := conn.Ping(ctx); err != nil {
			t.Fatal(err)
		}
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		if err := conn.Ping(cancelled); err == nil {
			t.Error("Ping with cancelled context should fail")
		}
	})

	t.Run("Schemas", func(t *testing.T) {
		got, err := conn.Schemas(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(got, schema) {
			t.Errorf("schemas %v do not contain %q", got, schema)
		}
	})

	t.Run("Tables", func(t *testing.T) {
		got, err := conn.Tables(ctx, schema)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, tb := range got {
			if tb.Schema != schema {
				t.Errorf("table %q has schema %q, want %q", tb.Name, tb.Schema, schema)
			}
			names = append(names, tb.Name)
		}
		for _, want := range []string{"users", "orders", "accounts", "invoices"} {
			if !slices.Contains(names, want) {
				t.Errorf("tables %v do not contain %q", names, want)
			}
		}
	})

	t.Run("Columns", func(t *testing.T) {
		cols, err := conn.Columns(ctx, schema, "users")
		if err != nil {
			t.Fatal(err)
		}
		if len(cols) != 3 {
			t.Fatalf("got %d columns, want 3: %+v", len(cols), cols)
		}
		id, name, status := cols[0], cols[1], cols[2]
		if id.Name != "id" || !id.IsPK || id.Nullable {
			t.Errorf("id column wrong: %+v", id)
		}
		if name.Name != "name" || name.IsPK || name.Nullable || name.Type == "" {
			t.Errorf("name column wrong: %+v", name)
		}
		if status.Name != "status" || !status.Nullable || status.Default == nil {
			t.Errorf("status column wrong: %+v", status)
		}
	})

	t.Run("Columns/CompositePK", func(t *testing.T) {
		cols, err := conn.Columns(ctx, schema, "accounts")
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cols {
			if !c.IsPK {
				t.Errorf("column %q should be part of the primary key", c.Name)
			}
		}
	})

	t.Run("ForeignKeys", func(t *testing.T) {
		fks, err := conn.ForeignKeys(ctx, schema, "orders")
		if err != nil {
			t.Fatal(err)
		}
		if len(fks) != 1 {
			t.Fatalf("got %d foreign keys, want 1: %+v", len(fks), fks)
		}
		fk := fks[0]
		if fk.RefSchema != schema || fk.RefTable != "users" ||
			!slices.Equal(fk.Columns, []string{"user_id"}) ||
			!slices.Equal(fk.RefColumns, []string{"id"}) {
			t.Errorf("unexpected foreign key: %+v", fk)
		}
	})

	t.Run("ForeignKeys/Composite", func(t *testing.T) {
		fks, err := conn.ForeignKeys(ctx, schema, "invoices")
		if err != nil {
			t.Fatal(err)
		}
		if len(fks) != 1 {
			t.Fatalf("got %d foreign keys, want 1: %+v", len(fks), fks)
		}
		fk := fks[0]
		if fk.RefTable != "accounts" ||
			!slices.Equal(fk.Columns, []string{"tenant_id", "account_id"}) ||
			!slices.Equal(fk.RefColumns, []string{"tenant_id", "id"}) {
			t.Errorf("unexpected foreign key: %+v", fk)
		}
	})

	t.Run("ForeignKeys/None", func(t *testing.T) {
		fks, err := conn.ForeignKeys(ctx, schema, "users")
		if err != nil {
			t.Fatal(err)
		}
		if len(fks) != 0 {
			t.Errorf("got %+v, want none", fks)
		}
	})

	t.Run("Query", func(t *testing.T) {
		rows, err := conn.Query(ctx, "SELECT id, name FROM users ORDER BY id")
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()

		cols := rows.Columns()
		if len(cols) != 2 || cols[0].Name != "id" || cols[1].Name != "name" {
			t.Fatalf("unexpected columns: %+v", cols)
		}

		var got []string
		for rows.Next() {
			v, err := rows.Values()
			if err != nil {
				t.Fatal(err)
			}
			name, ok := v[1].(string)
			if !ok {
				t.Fatalf("name is %T, want string", v[1])
			}
			got = append(got, fmt.Sprint(v[0])+":"+name)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if want := []string{"1:ann", "2:bob"}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("Query/Args", func(t *testing.T) {
		rows, err := conn.Query(ctx, "SELECT name FROM users WHERE id = "+conn.Dialect().Placeholder(1), 2)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		if !rows.Next() {
			t.Fatalf("no rows: %v", rows.Err())
		}
		v, err := rows.Values()
		if err != nil {
			t.Fatal(err)
		}
		if v[0] != "bob" {
			t.Errorf("got %v, want bob", v[0])
		}
	})

	t.Run("Query/NULL", func(t *testing.T) {
		rows, err := conn.Query(ctx, "SELECT NULL AS x")
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		if !rows.Next() {
			t.Fatalf("no rows: %v", rows.Err())
		}
		v, err := rows.Values()
		if err != nil {
			t.Fatal(err)
		}
		if v[0] != nil {
			t.Errorf("got %v, want nil", v[0])
		}
	})

	t.Run("Query/Invalid", func(t *testing.T) {
		rows, err := conn.Query(ctx, "SELEKT nothing")
		if err == nil {
			defer rows.Close()
			for rows.Next() {
			}
			err = rows.Err()
		}
		if err == nil {
			t.Error("invalid SQL should return an error")
		}
	})

	t.Run("Browse", func(t *testing.T) {
		cols, err := conn.Columns(ctx, schema, "users")
		if err != nil {
			t.Fatal(err)
		}
		tests := []struct {
			name  string
			b     db.Browse
			want  []string
			wantN int64
		}{
			{"all", db.Browse{}, []string{"1:ann", "2:bob"}, 2},
			{"page", db.Browse{Limit: 1, Offset: 1}, []string{"2:bob"}, 2},
			{"sort", db.Browse{Sort: &db.Sort{Column: "name", Desc: true}}, []string{"2:bob", "1:ann"}, 2},
			{"eq on integer", db.Browse{Filters: []db.Filter{{Column: "id", Op: db.OpEq, Value: "2"}}}, []string{"2:bob"}, 1},
			{"gt on integer", db.Browse{Filters: []db.Filter{{Column: "id", Op: db.OpGt, Value: "1"}}}, []string{"2:bob"}, 1},
			{"ne", db.Browse{Filters: []db.Filter{{Column: "name", Op: db.OpNe, Value: "ann"}}}, []string{"2:bob"}, 1},
			{"contains ignores case", db.Browse{Filters: []db.Filter{{Column: "name", Op: db.OpContains, Value: "AN"}}}, []string{"1:ann"}, 1},
			{"contains on integer", db.Browse{Filters: []db.Filter{{Column: "id", Op: db.OpContains, Value: "2"}}}, []string{"2:bob"}, 1},
			{"contains escapes wildcards", db.Browse{Filters: []db.Filter{{Column: "name", Op: db.OpContains, Value: "%"}}}, nil, 0},
			{"null", db.Browse{Filters: []db.Filter{{Column: "status", Op: db.OpNull}}}, nil, 0},
			{"two filters", db.Browse{Filters: []db.Filter{{Column: "id", Op: db.OpGt, Value: "0"}, {Column: "name", Op: db.OpEq, Value: "bob"}}}, []string{"2:bob"}, 1},
			{"not null", db.Browse{Filters: []db.Filter{{Column: "status", Op: db.OpNotNull}}}, []string{"1:ann", "2:bob"}, 2},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				b := tt.b
				b.Schema, b.Table = schema, "users"
				if b.Limit == 0 {
					b.Limit = 10
				}
				q, err := conn.Dialect().BuildBrowse(b, cols)
				if err != nil {
					t.Fatal(err)
				}

				var got []string
				for _, v := range queryAll(t, conn, q.Rows, q.Args) {
					got = append(got, fmt.Sprint(v[0])+":"+fmt.Sprint(v[1]))
				}
				if !slices.Equal(got, tt.want) {
					t.Errorf("rows = %v, want %v", got, tt.want)
				}

				count := queryAll(t, conn, q.Count, q.Args)
				if len(count) != 1 || fmt.Sprint(count[0][0]) != fmt.Sprint(tt.wantN) {
					t.Errorf("count = %v, want %d", count, tt.wantN)
				}
			})
		}
	})

	t.Run("Changes", func(t *testing.T) {
		cols, err := conn.Columns(ctx, schema, "users")
		if err != nil {
			t.Fatal(err)
		}
		exec := func(t *testing.T, tx db.Tx, c db.Change, want int64) {
			t.Helper()
			st, err := conn.Dialect().BuildChange(schema, "users", c, cols)
			if err != nil {
				t.Fatal(err)
			}
			n, err := tx.Exec(ctx, st.SQL, st.Args...)
			if err != nil {
				t.Fatalf("%s: %v", st.SQL, err)
			}
			if n != want {
				t.Errorf("%s: %d rows affected, want %d", st.Preview, n, want)
			}
		}
		name := func(v string) *string { return &v }
		key := map[string]string{"id": "10"}
		insert := "INSERT INTO " + conn.Dialect().Ident(schema, "users") + " (id, name) VALUES (10, 'tmp')"

		tx, err := conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, insert); err != nil {
			t.Fatal(err)
		}
		exec(t, tx, db.Change{Kind: db.ChangeUpdate, Key: key, Values: map[string]*string{"name": name("cam")}}, 1)
		exec(t, tx, db.Change{Kind: db.ChangeUpdate, Key: key, Values: map[string]*string{"name": name("cam")}}, 1)
		exec(t, tx, db.Change{Kind: db.ChangeUpdate, Key: key, Values: map[string]*string{"status": nil}}, 1)
		exec(t, tx, db.Change{Kind: db.ChangeUpdate, Key: map[string]string{"id": "99"}, Values: map[string]*string{"name": name("x")}}, 0)
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}

		row := func() [][]any {
			return queryAll(t, conn, "SELECT name, status FROM "+conn.Dialect().Ident(schema, "users")+" WHERE id = 10", nil)
		}
		if got := row(); len(got) != 1 || fmt.Sprint(got[0][0]) != "cam" || got[0][1] != nil {
			t.Fatalf("after commit: %v", got)
		}

		tx, err = conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		exec(t, tx, db.Change{Kind: db.ChangeDelete, Key: key}, 1)
		if err := tx.Rollback(ctx); err != nil {
			t.Fatal(err)
		}
		if got := row(); len(got) != 1 {
			t.Fatalf("rollback did not keep the row: %v", got)
		}

		tx, err = conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		exec(t, tx, db.Change{Kind: db.ChangeDelete, Key: key}, 1)
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		if got := row(); len(got) != 0 {
			t.Fatalf("delete did not remove the row: %v", got)
		}
	})

	t.Run("Inserts", func(t *testing.T) { runInserts(t, conn, schema) })
	t.Run("ErrorKinds", func(t *testing.T) { runErrorKinds(t, conn, schema) })
	t.Run("ColumnNames", func(t *testing.T) {
		got, err := conn.ColumnNames(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"id", "qty", "label", "doubled"}; !slices.Equal(got[schema]["items"], want) {
			t.Errorf("items = %v, want %v", got[schema]["items"], want)
		}
	})
	t.Run("Session", func(t *testing.T) { runSession(t, conn) })
	t.Run("Session/ReadOnly", func(t *testing.T) { runReadOnly(t, conn) })
	t.Run("Session/Cancel", func(t *testing.T) { runCancel(t, conn) })
}

func runErrorKinds(t *testing.T, conn db.Conn, schema string) {
	ctx := context.Background()
	users := conn.Dialect().Ident(schema, "users")
	tests := []struct {
		name string
		sql  string
		want error
	}{
		{"Unique", "INSERT INTO " + users + " (id, name) VALUES (1, 'dup')", db.ErrUniqueViolation},
		{"NotNull", "INSERT INTO " + users + " (id, name) VALUES (99, NULL)", db.ErrNotNullViolation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx, err := conn.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(ctx)
			_, err = tx.Exec(ctx, tt.sql)
			if got := db.Kind(err); got != tt.want {
				t.Errorf("Kind(%v) = %v, want %v", err, got, tt.want)
			}
		})
	}
}

func runInserts(t *testing.T, conn db.Conn, schema string) {
	ctx := context.Background()
	cols, err := conn.Columns(ctx, schema, "items")
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 4 {
		t.Fatalf("got %d columns, want 4: %+v", len(cols), cols)
	}
	for _, c := range cols {
		if c.Generated != (c.Name == "doubled") {
			t.Errorf("column %s: Generated = %v", c.Name, c.Generated)
		}
	}

	str := func(v string) *string { return &v }
	source := map[string]string{"id": "1"}
	tests := []struct {
		name   string
		change db.Change
		id     int
		want   string
	}{
		{"insert uses defaults", db.Change{Kind: db.ChangeInsert, Values: map[string]*string{"id": str("20")}}, 20, "[1 <nil> 2]"},
		{"insert", db.Change{Kind: db.ChangeInsert, Values: map[string]*string{"id": str("21"), "qty": str("3"), "label": nil}}, 21, "[3 <nil> 6]"},
		{"copy", db.Change{Kind: db.ChangeCopy, Key: source, Values: map[string]*string{"id": str("22")}}, 22, "[4 abc 8]"},
		{"copy with override", db.Change{Kind: db.ChangeCopy, Key: source, Values: map[string]*string{"id": str("23"), "qty": str("5"), "label": nil}}, 23, "[5 <nil> 10]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st, err := conn.Dialect().BuildChange(schema, "items", tt.change, cols)
			if err != nil {
				t.Fatal(err)
			}
			tx, err := conn.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(ctx)
			n, err := tx.Exec(ctx, st.SQL, st.Args...)
			if err != nil {
				t.Fatalf("%s: %v", st.SQL, err)
			}
			if n != 1 {
				t.Errorf("%s: %d rows affected, want 1", st.SQL, n)
			}
			if err := tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			got := queryAll(t, conn, fmt.Sprintf("SELECT qty, label, doubled FROM items WHERE id = %d", tt.id), nil)
			if len(got) != 1 || fmt.Sprint(got[0]) != tt.want {
				t.Errorf("row = %v, want %s", got, tt.want)
			}
		})
	}
}

func queryAll(t *testing.T, conn db.Conn, sql string, args []any) [][]any {
	t.Helper()
	rows, err := conn.Query(context.Background(), sql, args...)
	if err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	defer rows.Close()
	var out [][]any
	for rows.Next() {
		v, err := rows.Values()
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return out
}
