package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/vlnguyen910/goble/internal/connstr"
)

var ErrDriverNotRegistered = errors.New("driver not registered")

type OpenFunc func(ctx context.Context, cfg connstr.ConnConfig) (Conn, error)

var openers = map[connstr.Driver]OpenFunc{}

func Register(d connstr.Driver, f OpenFunc) {
	if _, ok := openers[d]; ok {
		panic(fmt.Sprintf("db: driver %v registered twice", d))
	}
	openers[d] = f
}

func Open(ctx context.Context, cfg connstr.ConnConfig) (Conn, error) {
	f, ok := openers[cfg.Driver]
	if !ok {
		return nil, fmt.Errorf("%w: %v", ErrDriverNotRegistered, cfg.Driver)
	}
	conn, err := f(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open %v: %w", cfg.Driver, err)
	}
	return conn, nil
}
