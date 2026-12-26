package db

import (
	"strconv"
	"strings"
)

type Dialect struct {
	quote    string
	numbered bool
}

var (
	DialectPostgres = Dialect{quote: `"`, numbered: true}
	DialectSQLite   = Dialect{quote: `"`}
	DialectMySQL    = Dialect{quote: "`"}
)

func (d Dialect) Ident(parts ...string) string {
	quoted := make([]string, len(parts))
	for i, p := range parts {
		quoted[i] = d.quote + strings.ReplaceAll(p, d.quote, d.quote+d.quote) + d.quote
	}
	return strings.Join(quoted, ".")
}

func (d Dialect) Placeholder(n int) string {
	if d.numbered {
		return "$" + strconv.Itoa(n)
	}
	return "?"
}

func (d Dialect) textType() string {
	if d.quote == "`" {
		return "CHAR"
	}
	return "TEXT"
}
