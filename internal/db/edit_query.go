package db

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

type ChangeKind string

const (
	ChangeUpdate ChangeKind = "update"
	ChangeDelete ChangeKind = "delete"
)

var ErrNoPrimaryKey = errors.New("table has no primary key")

type Change struct {
	Kind   ChangeKind         `json:"kind"`
	Key    map[string]string  `json:"key"`
	Values map[string]*string `json:"values"`
}

type Statement struct {
	SQL     string
	Args    []any
	Preview string
}

func (d Dialect) BuildChange(schema, table string, c Change, columns []Column) (Statement, error) {
	types := make(map[string]string, len(columns))
	var pk []string
	for _, col := range columns {
		types[col.Name] = col.Type
		if col.IsPK {
			pk = append(pk, col.Name)
		}
	}
	if len(pk) == 0 {
		return Statement{}, fmt.Errorf("%w: %s.%s", ErrNoPrimaryKey, schema, table)
	}
	if len(c.Key) != len(pk) {
		return Statement{}, fmt.Errorf("key must name exactly the primary key columns %v", pk)
	}

	b := &statementBuilder{d: d, types: types}
	target := d.Ident(schema, table)
	switch c.Kind {
	case ChangeUpdate:
		if len(c.Values) == 0 {
			return Statement{}, errors.New("update has no values")
		}
		b.write("UPDATE " + target + " SET ")
		for i, col := range slices.Sorted(maps.Keys(c.Values)) {
			if _, ok := types[col]; !ok {
				return Statement{}, fmt.Errorf("%w: %s", ErrUnknownColumn, col)
			}
			if i > 0 {
				b.write(", ")
			}
			b.write(d.Ident(col) + " = ")
			b.value(col, c.Values[col])
		}
	case ChangeDelete:
		b.write("DELETE FROM " + target)
	default:
		return Statement{}, fmt.Errorf("unknown change kind %q", c.Kind)
	}

	b.write(" WHERE ")
	for i, col := range pk {
		v, ok := c.Key[col]
		if !ok {
			return Statement{}, fmt.Errorf("key is missing primary key column %s", col)
		}
		if i > 0 {
			b.write(" AND ")
		}
		b.write(d.Ident(col) + " = ")
		b.value(col, &v)
	}
	return Statement{SQL: b.sql.String(), Args: b.args, Preview: b.preview.String()}, nil
}

type statementBuilder struct {
	d       Dialect
	types   map[string]string
	sql     strings.Builder
	preview strings.Builder
	args    []any
}

func (b *statementBuilder) write(s string) {
	b.sql.WriteString(s)
	b.preview.WriteString(s)
}

func (b *statementBuilder) value(col string, v *string) {
	if v == nil {
		b.write("NULL")
		return
	}
	b.args = append(b.args, *v)
	b.sql.WriteString(b.d.Placeholder(len(b.args)))
	b.preview.WriteString(b.d.literal(*v, b.types[col]))
}

var (
	numericType    = regexp.MustCompile(`(?i)^(int|integer|bigint|smallint|tinyint|mediumint|int2|int4|int8|serial|bigserial|smallserial|numeric|decimal|real|double|float|float4|float8)\b`)
	numericLiteral = regexp.MustCompile(`^-?\d+(\.\d+)?$`)
)

func (d Dialect) literal(v, colType string) string {
	if numericType.MatchString(colType) && numericLiteral.MatchString(v) {
		return v
	}
	v = strings.ReplaceAll(v, "'", "''")
	if d == DialectMySQL {
		v = strings.ReplaceAll(v, `\`, `\\`)
	}
	return "'" + v + "'"
}
