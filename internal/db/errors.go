package db

import (
	"context"
	"errors"
	"net"
)

var (
	ErrUnreachable         = errors.New("database server is unreachable")
	ErrTimeout             = errors.New("database did not respond in time")
	ErrAuthFailed          = errors.New("authentication failed")
	ErrDatabaseNotFound    = errors.New("database does not exist")
	ErrPermissionDenied    = errors.New("permission denied")
	ErrUniqueViolation     = errors.New("unique constraint violated")
	ErrForeignKeyViolation = errors.New("foreign key constraint violated")
	ErrNotNullViolation    = errors.New("not-null constraint violated")
)

type Classifier func(err error) error

var classifiers []Classifier

func RegisterClassifier(c Classifier) {
	classifiers = append(classifiers, c)
}

func Kind(err error) error {
	if err == nil {
		return nil
	}
	for _, classify := range classifiers {
		if kind := classify(err); kind != nil {
			return kind
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return ErrTimeout
	}
	if _, ok := errors.AsType[net.Error](err); ok {
		return ErrUnreachable
	}
	return nil
}
