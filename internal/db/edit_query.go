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
	ChangeInsert ChangeKind = "insert"
	ChangeCopy   ChangeKind = "copy"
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
	if c.Kind == ChangeInsert {
		if len(c.Key) != 0 {
			return Statement{}, errors.New("insert does not take a key")
		}
	} else if len(c.Key) != len(pk) {
		return Statement{}, fmt.Errorf("key must name exactly the primary key columns %v", pk)
	}

	for col := range c.Values {
		if _, ok := types[col]; !ok {
			return Statement{}, fmt.Errorf("%w: %s", ErrUnknownColumn, col)
		}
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
			if i > 0 {
				b.write(", ")
			}
			b.write(d.Ident(col) + " = ")
			b.value(col, c.Values[col])
		}
	case ChangeDelete:
		b.write("DELETE FROM " + target)
	case ChangeInsert:
		b.insert(target, c.Values, columns)
		return b.statement(), nil
	case ChangeCopy:
		if !b.copyRow(target, c.Values, columns) {
			return Statement{}, errors.New("copy needs a value for the primary key")
		}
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
	return b.statement(), nil
}

type statementBuilder struct {
	d       Dialect
	types   map[string]string
	sql     strings.Builder
	preview strings.Builder
	args    []any
}

func (b *statementBuilder) statement() Statement {
	return Statement{SQL: b.sql.String(), Args: b.args, Preview: b.preview.String()}
}

func (b *statementBuilder) insert(target string, values map[string]*string, columns []Column) {
	b.write("INSERT INTO " + target)
	if len(values) == 0 {
		if b.d == DialectMySQL {
			b.write(" () VALUES ()")
		} else {
			b.write(" DEFAULT VALUES")
		}
		return
	}
	var names []string
	for _, col := range columns {
		if _, ok := values[col.Name]; ok {
			names = append(names, col.Name)
		}
	}
	b.columnList(names)
	b.write(" VALUES (")
	for i, name := range names {
		if i > 0 {
			b.write(", ")
		}
		b.value(name, values[name])
	}
	b.write(")")
}

func (b *statementBuilder) copyRow(target string, values map[string]*string, columns []Column) bool {
	var names []string
	for _, col := range columns {
		_, set := values[col.Name]
		if set || !col.IsPK && !col.Generated {
			names = append(names, col.Name)
		}
	}
	if len(names) == 0 {
		return false
	}
	b.write("INSERT INTO " + target)
	b.columnList(names)
	b.write(" SELECT ")
	for i, name := range names {
		if i > 0 {
			b.write(", ")
		}
		if v, ok := values[name]; ok {
			b.value(name, v)
		} else {
			b.write(b.d.Ident(name))
		}
	}
	b.write(" FROM " + target)
	return true
}

func (b *statementBuilder) columnList(names []string) {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = b.d.Ident(name)
	}
	b.write(" (" + strings.Join(quoted, ", ") + ")")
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
