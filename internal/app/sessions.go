package app

import (
	"context"
	"errors"
	"sync"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
	"github.com/vlnguyen910/goble/internal/storage"
)

type Sessions struct {
	store *storage.Store
	mu    sync.Mutex
	conns map[string]db.Conn
}

func NewSessions(s *storage.Store) *Sessions {
	return &Sessions{store: s, conns: map[string]db.Conn{}}
}

func (s *Sessions) Connect(ctx context.Context, id string) (db.Conn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if conn, ok := s.conns[id]; ok {
		return conn, nil
	}

	cfg, err := s.store.Config(id)
	if err != nil {
		return nil, err
	}
	conn, err := db.Open(ctx, cfg)
	if err != nil {
		return nil, err
	}

	s.conns[id] = conn
	return conn, nil
}

func (s *Sessions) ConnectWith(ctx context.Context, id string, cfg connstr.ConnConfig) error {
	conn, err := db.Open(ctx, cfg)
	if err != nil {
		return err
	}

	s.mu.Lock()
	old := s.conns[id]
	s.conns[id] = conn
	s.mu.Unlock()

	if old != nil {
		return old.Close()
	}
	return nil
}

func (s *Sessions) Disconnect(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	conn, ok := s.conns[id]
	if !ok {
		return nil
	}
	delete(s.conns, id)
	return conn.Close()
}

func (s *Sessions) DisconnectAll() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var errs []error
	for id, conn := range s.conns {
		errs = append(errs, conn.Close())
		delete(s.conns, id)
	}
	return errors.Join(errs...)
}
