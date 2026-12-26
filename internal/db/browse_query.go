package db

import (
	"errors"
	"fmt"
	"slices"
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

type Op string

const (
	OpEq       Op = "eq"
	OpNe       Op = "ne"
	OpGt       Op = "gt"
	OpLt       Op = "lt"
	OpContains Op = "contains"
	OpNull     Op = "null"
	OpNotNull  Op = "notnull"
)

var ErrUnknownColumn = errors.New("unknown column")

type Filter struct {
	Column string `json:"column"`
	Op     Op     `json:"op"`
	Value  string `json:"value"`
}

type Sort struct {
	Column string `json:"column"`
	Desc   bool   `json:"desc"`
}

type Browse struct {
	Schema  string   `json:"schema"`
	Table   string   `json:"table"`
	Filters []Filter `json:"filters"`
	Sort    *Sort    `json:"sort"`
	Limit   int      `json:"limit"`
	Offset  int      `json:"offset"`
}

type BrowseSQL struct {
	Rows  string
	Count string
	Args  []any
}

func (d Dialect) BuildBrowse(b Browse, columns []Column) (BrowseSQL, error) {
	has := func(name string) bool {
		return slices.ContainsFunc(columns, func(c Column) bool { return c.Name == name })
	}

	from := " FROM " + d.Ident(b.Schema, b.Table)

	var conds []string
	var args []any
	for _, f := range b.Filters {
		if !has(f.Column) {
			return BrowseSQL{}, fmt.Errorf("%w: %s", ErrUnknownColumn, f.Column)
		}
		col := d.Ident(f.Column)
		next := d.Placeholder(len(args) + 1)
		switch f.Op {
		case OpNull:
			conds = append(conds, col+" IS NULL")
		case OpNotNull:
			conds = append(conds, col+" IS NOT NULL")
		case OpContains:
			conds = append(conds, fmt.Sprintf("LOWER(CAST(%s AS %s)) LIKE LOWER(%s) ESCAPE '!'", col, d.textType(), next))
			args = append(args, "%"+escapeLike(f.Value)+"%")
		case OpEq, OpNe, OpGt, OpLt:
			conds = append(conds, fmt.Sprintf("%s %s %s", col, comparison[f.Op], next))
			args = append(args, f.Value)
		default:
			return BrowseSQL{}, fmt.Errorf("unknown filter operator %q", f.Op)
		}
	}
	var where string
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	var order []string
	if s := b.Sort; s != nil {
		if !has(s.Column) {
			return BrowseSQL{}, fmt.Errorf("%w: %s", ErrUnknownColumn, s.Column)
		}
		dir := " ASC"
		if s.Desc {
			dir = " DESC"
		}
		order = append(order, d.Ident(s.Column)+dir)
	}
	for _, c := range columns {
		if c.IsPK && (b.Sort == nil || c.Name != b.Sort.Column) {
			order = append(order, d.Ident(c.Name)+" ASC")
		}
	}
	var orderBy string
	if len(order) > 0 {
		orderBy = " ORDER BY " + strings.Join(order, ", ")
	}

	return BrowseSQL{
		Rows:  fmt.Sprintf("SELECT *%s%s%s LIMIT %d OFFSET %d", from, where, orderBy, max(b.Limit, 0), max(b.Offset, 0)),
		Count: "SELECT COUNT(*)" + from + where,
		Args:  args,
	}, nil
}

var comparison = map[Op]string{OpEq: "=", OpNe: "<>", OpGt: ">", OpLt: "<"}

func escapeLike(s string) string {
	return strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(s)
}
