package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"sort"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/vlnguyen910/goble/internal/adapter/sqlrows"
	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
)

func init() {
	db.Register(connstr.DriverSQLite, Open)
	db.RegisterClassifier(classify)
}

type conn struct {
	db     *sql.DB
	memory bool
}

func Open(ctx context.Context, cfg connstr.ConnConfig) (db.Conn, error) {
	dsn, err := cfg.DSN()
	if err != nil {
		return nil, fmt.Errorf("sqlite: %w", err)
	}
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlite: open: %w", err)
	}
	memory := strings.Contains(cfg.Database, ":memory:")
	if memory {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("sqlite: ping: %w", err)
	}
	return &conn{db: sqlDB, memory: memory}, nil
}

func (c *conn) Dialect() db.Dialect { return db.DialectSQLite }

func (c *conn) Ping(ctx context.Context) error { return c.db.PingContext(ctx) }

func (c *conn) Close() error { return c.db.Close() }

func (c *conn) Begin(ctx context.Context) (db.Tx, error) { return sqlrows.Begin(ctx, c.db) }

func (c *conn) Query(ctx context.Context, query string, args ...any) (db.Rows, error) {
	return sqlrows.Query(ctx, c.db, query, args...)
}

func (c *conn) Schemas(ctx context.Context) ([]string, error) {
	rows, err := c.db.QueryContext(ctx, "PRAGMA database_list")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schemas []string
	for rows.Next() {
		var seq int
		var name, file sql.NullString
		if err := rows.Scan(&seq, &name, &file); err != nil {
			return nil, err
		}
		schemas = append(schemas, name.String)
	}
	return schemas, rows.Err()
}

func (c *conn) Tables(ctx context.Context, schema string) ([]db.Table, error) {
	query := fmt.Sprintf(
		"SELECT name FROM %s.sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite\\_%%' ESCAPE '\\' ORDER BY name",
		quote(schema))
	rows, err := c.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []db.Table
	for rows.Next() {
		t := db.Table{Schema: schema}
		if err := rows.Scan(&t.Name); err != nil {
			return nil, err
		}
		tables = append(tables, t)
	}
	return tables, rows.Err()
}

// PRAGMA table_xinfo reports 1 for hidden virtual-table columns, 2 and 3 for generated columns.
const hiddenVirtualTable = 1

type tableInfo struct {
	db.Column
	pk int
}

func (c *conn) tableInfo(ctx context.Context, schema, table string) ([]tableInfo, error) {
	rows, err := c.db.QueryContext(ctx, fmt.Sprintf("PRAGMA %s.table_xinfo(%s)", quote(schema), quote(table)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var infos []tableInfo
	for rows.Next() {
		var (
			cid     int
			name    string
			typ     string
			notNull int
			dflt    sql.NullString
			pk      int
			hidden  int
		)
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk, &hidden); err != nil {
			return nil, err
		}
		if hidden == hiddenVirtualTable {
			continue
		}
		col := db.Column{
			Name:      name,
			Type:      typ,
			Nullable:  notNull == 0 && pk == 0,
			IsPK:      pk > 0,
			Generated: hidden > hiddenVirtualTable,
		}
		if dflt.Valid {
			col.Default = &dflt.String
		}
		infos = append(infos, tableInfo{Column: col, pk: pk})
	}
	return infos, rows.Err()
}

func (c *conn) Columns(ctx context.Context, schema, table string) ([]db.Column, error) {
	infos, err := c.tableInfo(ctx, schema, table)
	if err != nil {
		return nil, err
	}
	cols := make([]db.Column, len(infos))
	for i, info := range infos {
		cols[i] = info.Column
	}
	return cols, nil
}

func (c *conn) ColumnNames(ctx context.Context) (db.SchemaColumns, error) {
	schemas, err := c.Schemas(ctx)
	if err != nil {
		return nil, err
	}
	out := db.SchemaColumns{}
	for _, schema := range schemas {
		if err := c.addColumnNames(ctx, schema, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (c *conn) addColumnNames(ctx context.Context, schema string, out db.SchemaColumns) error {
	rows, err := c.db.QueryContext(ctx, fmt.Sprintf(`SELECT m.name, p.name
		FROM %s.sqlite_master m JOIN pragma_table_xinfo(m.name, ?) p
		WHERE m.type IN ('table', 'view') AND m.name NOT LIKE 'sqlite\_%%' ESCAPE '\' AND p.hidden <> 1
		ORDER BY m.name, p.cid`, quote(schema)), schema)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var table, column string
		if err := rows.Scan(&table, &column); err != nil {
			return err
		}
		out.Add(schema, table, column)
	}
	return rows.Err()
}

func (c *conn) ForeignKeys(ctx context.Context, schema, table string) ([]db.ForeignKey, error) {
	rows, err := c.db.QueryContext(ctx, fmt.Sprintf("PRAGMA %s.foreign_key_list(%s)", quote(schema), quote(table)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byID := map[int]*db.ForeignKey{}
	var ids []int
	for rows.Next() {
		var (
			id, seq              int
			refTable, from       string
			to                   sql.NullString
			onUpdate, onDel, mtc string
		)
		if err := rows.Scan(&id, &seq, &refTable, &from, &to, &onUpdate, &onDel, &mtc); err != nil {
			return nil, err
		}
		fk, ok := byID[id]
		if !ok {
			fk = &db.ForeignKey{RefSchema: schema, RefTable: refTable}
			byID[id] = fk
			ids = append(ids, id)
		}
		fk.Columns = append(fk.Columns, from)
		fk.RefColumns = append(fk.RefColumns, to.String)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	sort.Ints(ids)
	fks := make([]db.ForeignKey, 0, len(ids))
	for _, id := range ids {
		fk := byID[id]
		if slices.Contains(fk.RefColumns, "") {
			if err := c.fillImplicitRef(ctx, schema, fk); err != nil {
				return nil, err
			}
		}
		fks = append(fks, *fk)
	}
	return fks, nil
}

// SQLite leaves the target column NULL when a foreign key implicitly references the parent's primary key.
func (c *conn) fillImplicitRef(ctx context.Context, schema string, fk *db.ForeignKey) error {
	infos, err := c.tableInfo(ctx, schema, fk.RefTable)
	if err != nil {
		return err
	}
	var pks []tableInfo
	for _, info := range infos {
		if info.pk > 0 {
			pks = append(pks, info)
		}
	}
	sort.Slice(pks, func(i, j int) bool { return pks[i].pk < pks[j].pk })
	if len(pks) != len(fk.RefColumns) {
		return fmt.Errorf("sqlite: cannot resolve foreign key target in %q", fk.RefTable)
	}
	for i, pk := range pks {
		fk.RefColumns[i] = pk.Name
	}
	return nil
}

func quote(ident string) string {
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}
