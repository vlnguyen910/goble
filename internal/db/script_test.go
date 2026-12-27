package db

import (
	"slices"
	"testing"
)

func TestSplitScript(t *testing.T) {
	tests := []struct {
		name string
		d    Dialect
		in   string
		want []string
	}{
		{"empty", DialectPostgres, "  \n-- only a comment\n;;", nil},
		{"two", DialectPostgres, "SELECT 1; SELECT 2", []string{"SELECT 1", "SELECT 2"}},
		{"quotes", DialectPostgres, `SELECT ';''', ";" ; SELECT 2;`, []string{`SELECT ';''', ";"`, "SELECT 2"}},
		{"backslash is plain in postgres", DialectPostgres, `SELECT '\'; SELECT 2`, []string{`SELECT '\'`, "SELECT 2"}},
		{"escape string in postgres", DialectPostgres, `SELECT E'\';'; SELECT 2`, []string{`SELECT E'\';'`, "SELECT 2"}},
		{"backslash escapes in mysql", DialectMySQL, `SELECT '\';'; SELECT 2`, []string{`SELECT '\';'`, "SELECT 2"}},
		{"comments", DialectPostgres, "SELECT 1 -- a;b\n; /* x; /* y; */ ; */ SELECT 2", []string{"SELECT 1 -- a;b", "/* x; /* y; */ ; */ SELECT 2"}},
		{"mysql hash comment", DialectMySQL, "SELECT 1 # a;b\n; SELECT 2", []string{"SELECT 1 # a;b", "SELECT 2"}},
		{"mysql double minus", DialectMySQL, "SELECT 5--1; SELECT 2", []string{"SELECT 5--1", "SELECT 2"}},
		{"dollar quotes", DialectPostgres, "DO $x$ BEGIN; $$;$$ END $x$; SELECT $1", []string{"DO $x$ BEGIN; $$;$$ END $x$", "SELECT $1"}},
		{"transaction", DialectPostgres, "BEGIN; SELECT 1; END; SELECT 2", []string{"BEGIN", "SELECT 1", "END", "SELECT 2"}},
		{"trigger body", DialectSQLite,
			"CREATE TRIGGER t AFTER INSERT ON a BEGIN UPDATE a SET x = CASE WHEN 1 THEN 2 END; DELETE FROM b; END; SELECT 1",
			[]string{"CREATE TRIGGER t AFTER INSERT ON a BEGIN UPDATE a SET x = CASE WHEN 1 THEN 2 END; DELETE FROM b; END", "SELECT 1"}},
		{"trigger without block", DialectMySQL, "CREATE TRIGGER t BEFORE INSERT ON a FOR EACH ROW SET NEW.x = 1; SELECT 1",
			[]string{"CREATE TRIGGER t BEFORE INSERT ON a FOR EACH ROW SET NEW.x = 1", "SELECT 1"}},
		{"unterminated string", DialectPostgres, "SELECT 'a; b", []string{"SELECT 'a; b"}},
		{"unicode", DialectPostgres, "SELECT 'đ;ó' AS tên; SELECT 2", []string{"SELECT 'đ;ó' AS tên", "SELECT 2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.d.SplitScript(tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestLeadingWords(t *testing.T) {
	got := DialectPostgres.LeadingWords("/* a */ (select 1) -- x", 2)
	if !slices.Equal(got, []string{"SELECT", "1"}) {
		t.Errorf("got %q", got)
	}
	if got := DialectMySQL.LeadingWords("start transaction", 5); !slices.Equal(got, []string{"START", "TRANSACTION"}) {
		t.Errorf("got %q", got)
	}
}
