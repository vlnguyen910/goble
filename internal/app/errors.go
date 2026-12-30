package app

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
	"github.com/vlnguyen910/goble/internal/storage"
)

const codeInternal = "internal"

type errorCode struct {
	err   error
	code  string
	level slog.Level
}

var errorCodes = []errorCode{
	{connstr.ErrEmptyConnString, "conn_string_empty", slog.LevelDebug},
	{connstr.ErrInvalidURL, "conn_string_invalid", slog.LevelDebug},
	{connstr.ErrUnsupportedScheme, "unsupported_driver", slog.LevelDebug},
	{connstr.ErrUnsupportedDriver, "unsupported_driver", slog.LevelDebug},
	{connstr.ErrInvalidPort, "invalid_port", slog.LevelDebug},
	{connstr.ErrMissingHost, "missing_host", slog.LevelDebug},
	{connstr.ErrSQLiteHost, "sqlite_path_invalid", slog.LevelDebug},
	{connstr.ErrSQLiteMissingPath, "sqlite_path_invalid", slog.LevelDebug},
	{ErrNameRequired, "name_required", slog.LevelDebug},
	{ErrEmptyScript, "empty_script", slog.LevelDebug},
	{ErrUnsavedConn, "unsaved_connection", slog.LevelDebug},
	{ErrReadOnly, "read_only", slog.LevelDebug},

	{storage.ErrPasswordRequired, "password_required", slog.LevelInfo},
	{ErrNotConnected, "not_connected", slog.LevelInfo},
	{ErrNoTransaction, "no_transaction", slog.LevelInfo},
	{ErrRowNotMatched, "row_not_matched", slog.LevelInfo},
	{db.ErrNoPrimaryKey, "no_primary_key", slog.LevelInfo},
	{db.ErrUniqueViolation, "unique_violation", slog.LevelInfo},
	{db.ErrForeignKeyViolation, "foreign_key_violation", slog.LevelInfo},
	{db.ErrNotNullViolation, "not_null_violation", slog.LevelInfo},

	{storage.ErrNotFound, "connection_not_found", slog.LevelWarn},
	{storage.ErrQueryNotFound, "query_not_found", slog.LevelWarn},
	{ErrTableNotFound, "table_not_found", slog.LevelWarn},
	{db.ErrUnknownColumn, "unknown_column", slog.LevelWarn},
	{db.ErrUnreachable, "unreachable", slog.LevelWarn},
	{db.ErrTimeout, "timeout", slog.LevelWarn},
	{db.ErrAuthFailed, "auth_failed", slog.LevelWarn},
	{db.ErrDatabaseNotFound, "database_not_found", slog.LevelWarn},
	{db.ErrPermissionDenied, "permission_denied", slog.LevelWarn},
}

type callError struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

func MarshalError(log *slog.Logger) func(error) []byte {
	return func(err error) []byte {
		ec := lookup(err)
		log.Log(context.Background(), ec.level, "call failed", "code", ec.code, "err", err)
		b, _ := json.Marshal(callError{Code: ec.code, Detail: err.Error()})
		return b
	}
}

func lookup(err error) errorCode {
	for _, target := range []error{err, db.Kind(err)} {
		for _, ec := range errorCodes {
			if errors.Is(target, ec.err) {
				return ec
			}
		}
	}
	return errorCode{code: codeInternal, level: slog.LevelError}
}
