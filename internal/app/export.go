package app

import (
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/vlnguyen910/goble/internal/db"
)

type ExportFormat string

const (
	ExportCSV  ExportFormat = "csv"
	ExportJSON ExportFormat = "json"
)

type rowWriter interface {
	writeRow(values []any) error
	finish() error
}

func (s *QueryService) Export(ctx context.Context, id, script string, format ExportFormat, path string) (n int64, err error) {
	conn, err := s.sessions.Connect(ctx, id)
	if err != nil {
		return 0, err
	}
	stmts := conn.Dialect().SplitScript(script)
	if len(stmts) != 1 {
		return 0, ErrOneStatement
	}
	// Exporting runs the statement again, so it must never be able to write.
	sess, err := conn.Session(ctx, db.SessionOptions{ReadOnly: true})
	if err != nil {
		return 0, err
	}
	defer sess.Close()
	rows, err := sess.Query(ctx, stmts[0])
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	if len(rows.Columns()) == 0 {
		return 0, errors.Join(ErrNoColumns, rows.Err())
	}

	err = replaceFile(path, func(w io.Writer) error {
		n, err = exportRows(w, rows, format)
		return err
	})
	return n, err
}

func replaceFile(path string, write func(io.Writer) error) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+"-*.part")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	buf := bufio.NewWriterSize(tmp, 1<<20)
	if err := errors.Join(write(buf), buf.Flush(), tmp.Close()); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func exportRows(w io.Writer, rows db.Rows, format ExportFormat) (int64, error) {
	var out rowWriter
	var err error
	switch format {
	case ExportCSV:
		out, err = newCSVWriter(w, rows.Columns())
	case ExportJSON:
		out, err = newJSONWriter(w, rows.Columns())
	default:
		return 0, fmt.Errorf("unknown export format %q", format)
	}
	if err != nil {
		return 0, err
	}

	var n int64
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return n, err
		}
		if err := out.writeRow(values); err != nil {
			return n, err
		}
		n++
	}
	return n, errors.Join(rows.Err(), out.finish())
}

type csvWriter struct {
	w      *csv.Writer
	record []string
}

func newCSVWriter(w io.Writer, cols []db.Column) (*csvWriter, error) {
	c := &csvWriter{w: csv.NewWriter(w), record: make([]string, len(cols))}
	for i, col := range cols {
		c.record[i] = col.Name
	}
	return c, c.w.Write(c.record)
}

func (c *csvWriter) writeRow(values []any) error {
	for i, v := range values {
		c.record[i] = exportText(v)
	}
	return c.w.Write(c.record)
}

func (c *csvWriter) finish() error {
	c.w.Flush()
	return c.w.Error()
}

func exportText(v any) string {
	if b, ok := v.([]byte); ok {
		return hex.EncodeToString(b)
	}
	switch cell := toCell(v).(type) {
	case nil:
		return ""
	case string:
		return cell
	default:
		return fmt.Sprint(cell)
	}
}

type jsonWriter struct {
	w     io.Writer
	keys  [][]byte
	line  bytes.Buffer
	wrote bool
}

func newJSONWriter(w io.Writer, cols []db.Column) (*jsonWriter, error) {
	j := &jsonWriter{w: w}
	seen := map[string]int{}
	for _, col := range cols {
		name := col.Name
		seen[name]++
		if n := seen[name]; n > 1 {
			name = fmt.Sprintf("%s_%d", name, n)
		}
		key, err := encodeJSON(name)
		if err != nil {
			return nil, err
		}
		j.keys = append(j.keys, key)
	}
	_, err := io.WriteString(w, "[")
	return j, err
}

func (j *jsonWriter) writeRow(values []any) error {
	j.line.Reset()
	if j.wrote {
		j.line.WriteByte(',')
	}
	j.wrote = true
	j.line.WriteString("\n{")
	for i, v := range values {
		if i > 0 {
			j.line.WriteByte(',')
		}
		j.line.Write(j.keys[i])
		j.line.WriteByte(':')
		val, err := exportJSONValue(v)
		if err != nil {
			return err
		}
		j.line.Write(val)
	}
	j.line.WriteByte('}')
	_, err := j.w.Write(j.line.Bytes())
	return err
}

func (j *jsonWriter) finish() error {
	_, err := io.WriteString(j.w, "\n]\n")
	return err
}

func exportJSONValue(v any) ([]byte, error) {
	switch v.(type) {
	case nil, bool, int, int8, int16, int32, int64, uint8, uint16, uint32, uint64, float32, float64, map[string]any, []any:
		// NaN, infinity and driver-specific values inside arrays have no JSON form; those fall back to text.
		if b, err := encodeJSON(v); err == nil {
			return b, nil
		}
	}
	return encodeJSON(exportText(v))
}

func encodeJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
