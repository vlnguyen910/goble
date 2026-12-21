package dbtest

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
	`INSERT INTO users (id, name) VALUES (1, 'ann'), (2, 'bob')`,
}

// Run executes the shared adapter contract. placeholder is the dialect's first
// bind parameter, e.g. "$1" or "?".
func Run(t *testing.T, conn db.Conn, schema, placeholder string) {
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
		rows, err := conn.Query(ctx, "SELECT name FROM users WHERE id = "+placeholder, 2)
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
}
