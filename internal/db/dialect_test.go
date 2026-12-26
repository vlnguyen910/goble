package db_test

import (
	"testing"

	"github.com/vlnguyen910/goble/internal/db"
)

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
