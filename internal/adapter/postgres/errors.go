package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/vlnguyen910/goble/internal/db"
)

const (
	codeInvalidAuthorization  = "28000"
	codeInvalidPassword       = "28P01"
	codeInvalidCatalogName    = "3D000"
	codeInsufficientPrivilege = "42501"
	codeUniqueViolation       = "23505"
	codeForeignKeyViolation   = "23503"
	codeNotNullViolation      = "23502"
)

func classify(err error) error {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if !ok {
		return nil
	}
	switch pgErr.Code {
	case codeInvalidAuthorization, codeInvalidPassword:
		return db.ErrAuthFailed
	case codeInvalidCatalogName:
		return db.ErrDatabaseNotFound
	case codeInsufficientPrivilege:
		return db.ErrPermissionDenied
	case codeUniqueViolation:
		return db.ErrUniqueViolation
	case codeForeignKeyViolation:
		return db.ErrForeignKeyViolation
	case codeNotNullViolation:
		return db.ErrNotNullViolation
	}
	return nil
}
