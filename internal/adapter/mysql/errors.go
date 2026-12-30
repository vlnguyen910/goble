package mysql

import (
	"errors"

	"github.com/go-sql-driver/mysql"

	"github.com/vlnguyen910/goble/internal/db"
)

const (
	errDBAccessDenied     = 1044
	errAccessDenied       = 1045
	errBadDB              = 1049
	errBadNull            = 1048
	errDupEntry           = 1062
	errTableAccessDenied  = 1142
	errColumnAccessDenied = 1143
	errRowIsReferenced    = 1451
	errNoReferencedRow    = 1452
	errNoDefaultForField  = 1364
)

func classify(err error) error {
	myErr, ok := errors.AsType[*mysql.MySQLError](err)
	if !ok {
		return nil
	}
	switch myErr.Number {
	case errAccessDenied:
		return db.ErrAuthFailed
	case errBadDB:
		return db.ErrDatabaseNotFound
	case errDBAccessDenied, errTableAccessDenied, errColumnAccessDenied:
		return db.ErrPermissionDenied
	case errDupEntry:
		return db.ErrUniqueViolation
	case errRowIsReferenced, errNoReferencedRow:
		return db.ErrForeignKeyViolation
	case errBadNull, errNoDefaultForField:
		return db.ErrNotNullViolation
	}
	return nil
}
