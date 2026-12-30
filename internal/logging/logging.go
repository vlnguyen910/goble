package logging

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxFileSize = 5 << 20
	levelEnv    = "GOBLE_LOG"
)

type Logs struct {
	App   *slog.Logger
	Wails *slog.Logger
	file  *os.File
}

func Open(path string) (*Logs, error) {
	level := defaultLevel
	if s := os.Getenv(levelEnv); s != "" {
		if err := level.UnmarshalText([]byte(s)); err != nil {
			return nil, fmt.Errorf("logging: %s: %w", levelEnv, err)
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("logging: %w", err)
	}
	if err := rotate(path); err != nil {
		return nil, fmt.Errorf("logging: rotate: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, fmt.Errorf("logging: %w", err)
	}

	return &Logs{
		App: slog.New(newHandler(f, level)),
		// Wails logs every IPC message at debug level, binding arguments such as passwords included.
		Wails: slog.New(skipCallErrors{newHandler(f, max(level, slog.LevelInfo))}).With("source", "wails"),
		file:  f,
	}, nil
}

func (l *Logs) Close() error { return l.file.Close() }

func newHandler(file io.Writer, level slog.Level) slog.Handler {
	opts := &slog.HandlerOptions{Level: level}
	h := slog.Handler(slog.NewJSONHandler(file, opts))
	if devMode {
		h = slog.NewMultiHandler(h, slog.NewTextHandler(os.Stderr, opts))
	}
	return h
}

// skipCallErrors drops the errors returned by bound methods, which app.MarshalError already logs.
type skipCallErrors struct {
	slog.Handler
}

func (h skipCallErrors) Handle(ctx context.Context, r slog.Record) error {
	if strings.HasPrefix(r.Message, "Binding call failed: Bound method returned an error") {
		return nil
	}
	return h.Handler.Handle(ctx, r)
}

func (h skipCallErrors) WithAttrs(attrs []slog.Attr) slog.Handler {
	return skipCallErrors{h.Handler.WithAttrs(attrs)}
}

func (h skipCallErrors) WithGroup(name string) slog.Handler {
	return skipCallErrors{h.Handler.WithGroup(name)}
}

func rotate(path string) error {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Size() < maxFileSize {
		return nil
	}
	return os.Rename(path, path+".1")
}
