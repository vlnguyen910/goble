//go:build production

package logging

import "log/slog"

const (
	devMode      = false
	defaultLevel = slog.LevelInfo
)
