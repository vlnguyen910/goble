package cli

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
	"github.com/vlnguyen910/goble/internal/storage"
)

var ErrUsage = errors.New("usage")

const usage = `usage: goble <command> [arguments]

commands:
  add <name> <url>                 save a connection ("-" for read from input)
  list                             list saved connections
  rm <name>                        remove a connection
  tables <name>                    list tables
  describe <name> <schema.table>   show columns and foreign keys
  query [-n rows] <name> <sql>     run SQL (default limit: 100 rows)`

type App struct {
	Store *storage.Store
	In    io.Reader
	Out   io.Writer
}

func (a *App) Run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return usageError("missing command")
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "add":
		return a.add(rest)
	case "list":
		return a.list()
	case "rm":
		return a.remove(rest)
	case "tables":
		return a.tables(ctx, rest)
	case "describe":
		return a.describe(ctx, rest)
	case "query":
		return a.query(ctx, rest)
	default:
		return usageError("unknown command %q", cmd)
	}
}

func usageError(format string, args ...any) error {
	return fmt.Errorf("%w: %s\n\n%s", ErrUsage, fmt.Sprintf(format, args...), usage)
}

func (a *App) add(args []string) error {
	if len(args) != 2 {
		return usageError("add needs <name> and <url>")
	}
	name, raw := args[0], args[1]

	if raw == "-" {
		line, err := bufio.NewReader(a.In).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("read url from stdin: %w", err)
		}
		raw = strings.TrimSpace(line)
	}

	conns, err := a.Store.List()
	if err != nil {
		return err
	}
	for _, c := range conns {
		if c.Name == name {
			return fmt.Errorf("connection %q already exists", name)
		}
	}

	cfg, err := connstr.Parse(raw)
	if err != nil {
		return err
	}
	conn, password := storage.FromConfig(name, cfg)
	saved, err := a.Store.Save(conn, password)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.Out, "saved %s (%s)\n", saved.Name, saved.ID)
	return nil
}

func (a *App) list() error {
	conns, err := a.Store.List()
	if err != nil {
		return err
	}
	tw := tabwriter.NewWriter(a.Out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tDRIVER\tTARGET\tID")
	for _, c := range conns {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", c.Name, c.Driver, target(c), c.ID)
	}
	return tw.Flush()
}

func target(c storage.SavedConn) string {
	if c.Host == "" {
		return c.Database
	}
	t := c.Host
	if c.Port != 0 {
		t = fmt.Sprintf("%s:%d", t, c.Port)
	}
	if c.Database != "" {
		t += "/" + c.Database
	}
	return t
}

func (a *App) remove(args []string) error {
	if len(args) != 1 {
		return usageError("rm needs <name>")
	}
	saved, err := a.find(args[0])
	if err != nil {
		return err
	}
	return a.Store.Delete(saved.ID)
}

func (a *App) tables(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return usageError("tables needs <name>")
	}
	conn, err := a.open(ctx, args[0])
	if err != nil {
		return err
	}
	defer conn.Close()

	schemas, err := conn.Schemas(ctx)
	if err != nil {
		return err
	}
	for _, schema := range schemas {
		tables, err := conn.Tables(ctx, schema)
		if err != nil {
			return err
		}
		for _, t := range tables {
			fmt.Fprintf(a.Out, "%s.%s\n", t.Schema, t.Name)
		}
	}
	return nil
}

func (a *App) describe(ctx context.Context, args []string) error {
	if len(args) != 2 {
		return usageError("describe needs <name> and <schema.table>")
	}
	schema, table, ok := strings.Cut(args[1], ".")
	if !ok {
		return usageError("table must be written as <schema.table>")
	}
	conn, err := a.open(ctx, args[0])
	if err != nil {
		return err
	}
	defer conn.Close()

	cols, err := conn.Columns(ctx, schema, table)
	if err != nil {
		return err
	}
	tw := tabwriter.NewWriter(a.Out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "COLUMN\tTYPE\tNULL\tPK\tDEFAULT")
	for _, c := range cols {
		dflt := ""
		if c.Default != nil {
			dflt = *c.Default
		}
		fmt.Fprintf(tw, "%s\t%s\t%t\t%t\t%s\n", c.Name, c.Type, c.Nullable, c.IsPK, dflt)
	}
	if err := tw.Flush(); err != nil {
		return err
	}

	fks, err := conn.ForeignKeys(ctx, schema, table)
	if err != nil {
		return err
	}
	for _, fk := range fks {
		fmt.Fprintf(a.Out, "fk (%s) -> %s.%s (%s)\n",
			strings.Join(fk.Columns, ", "), fk.RefSchema, fk.RefTable, strings.Join(fk.RefColumns, ", "))
	}
	return nil
}

func (a *App) query(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("query", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	limit := fs.Int("n", 100, "maximum rows to print")
	if err := fs.Parse(args); err != nil {
		return usageError("%v", err)
	}
	if fs.NArg() != 2 {
		return usageError("query needs <name> and <sql>")
	}
	if *limit < 1 {
		return usageError("-n must be at least 1")
	}

	conn, err := a.open(ctx, fs.Arg(0))
	if err != nil {
		return err
	}
	defer conn.Close()

	rows, err := conn.Query(ctx, fs.Arg(1))
	if err != nil {
		return err
	}
	defer rows.Close()

	cols := rows.Columns()
	if len(cols) == 0 {
		return rows.Close()
	}

	tw := tabwriter.NewWriter(a.Out, 0, 4, 2, ' ', 0)
	names := make([]string, len(cols))
	for i, c := range cols {
		names[i] = c.Name
	}
	fmt.Fprintln(tw, strings.Join(names, "\t"))

	printed, truncated := 0, false
	for rows.Next() {
		if printed == *limit {
			truncated = true
			break
		}
		values, err := rows.Values()
		if err != nil {
			return err
		}
		cells := make([]string, len(values))
		for i, v := range values {
			cells[i] = formatValue(v)
		}
		fmt.Fprintln(tw, strings.Join(cells, "\t"))
		printed++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if truncated {
		fmt.Fprintf(a.Out, "(truncated at %d rows)\n", *limit)
	}
	return nil
}

func formatValue(v any) string {
	switch x := v.(type) {
	case nil:
		return "NULL"
	case []byte:
		return fmt.Sprintf("<%d bytes>", len(x))
	case string:
		return strings.NewReplacer("\n", `\n`, "\t", `\t`).Replace(x)
	default:
		return fmt.Sprint(x)
	}
}

func (a *App) find(nameOrID string) (storage.SavedConn, error) {
	conns, err := a.Store.List()
	if err != nil {
		return storage.SavedConn{}, err
	}
	for _, c := range conns {
		if c.Name == nameOrID || c.ID == nameOrID {
			return c, nil
		}
	}
	return storage.SavedConn{}, fmt.Errorf("%w: %q", storage.ErrNotFound, nameOrID)
}

func (a *App) open(ctx context.Context, nameOrID string) (db.Conn, error) {
	saved, err := a.find(nameOrID)
	if err != nil {
		return nil, err
	}
	cfg, err := a.Store.Config(saved.ID)
	if err != nil {
		return nil, err
	}
	return db.Open(ctx, cfg)
}
