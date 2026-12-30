//go:build !production

package logging

import "log/slog"

const (
	devMode      = true
	defaultLevel = slog.LevelDebug
)
