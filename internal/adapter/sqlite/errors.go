package sqlite

import (
	"errors"

	sqlitedriver "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/vlnguyen910/goble/internal/db"
)

const primaryCodeMask = 0xff

func classify(err error) error {
	sqlErr, ok := errors.AsType[*sqlitedriver.Error](err)
	if !ok {
		return nil
	}
	switch sqlErr.Code() {
	case sqlite3.SQLITE_CONSTRAINT_UNIQUE, sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY:
		return db.ErrUniqueViolation
	case sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY:
		return db.ErrForeignKeyViolation
	case sqlite3.SQLITE_CONSTRAINT_NOTNULL:
		return db.ErrNotNullViolation
	}
	switch sqlErr.Code() & primaryCodeMask {
	case sqlite3.SQLITE_CANTOPEN:
		return db.ErrDatabaseNotFound
	case sqlite3.SQLITE_READONLY, sqlite3.SQLITE_PERM:
		return db.ErrPermissionDenied
	}
	return nil
}
