package app

import (
	"context"
	"errors"
	"sync"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
	"github.com/vlnguyen910/goble/internal/storage"
)

var ErrNotConnected = errors.New("not connected")

type session struct {
	conn     db.Conn
	readOnly bool
}

type Sessions struct {
	store *storage.Store
	mu    sync.Mutex
	conns map[string]*session
}

func NewSessions(s *storage.Store) *Sessions {
	return &Sessions{store: s, conns: map[string]*session{}}
}

func (s *Sessions) Connect(ctx context.Context, id string) (db.Conn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if sess, ok := s.conns[id]; ok {
		return sess.conn, nil
	}

	saved, err := s.store.Get(id)
	if err != nil {
		return nil, err
	}
	cfg, err := s.store.Config(id)
	if err != nil {
		return nil, err
	}
	conn, err := db.Open(ctx, cfg)
	if err != nil {
		return nil, err
	}

	s.conns[id] = &session{conn: conn, readOnly: saved.Env == storage.EnvProduction}
	return conn, nil
}

func (s *Sessions) ConnectWith(ctx context.Context, id string, cfg connstr.ConnConfig, readOnly bool) error {
	conn, err := db.Open(ctx, cfg)
	if err != nil {
		return err
	}

	s.mu.Lock()
	old := s.conns[id]
	s.conns[id] = &session{conn: conn, readOnly: readOnly}
	s.mu.Unlock()

	if old != nil {
		return old.conn.Close()
	}
	return nil
}

func (s *Sessions) ReadOnly(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	sess, ok := s.conns[id]
	return !ok || sess.readOnly
}

func (s *Sessions) SetReadOnly(id string, readOnly bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sess, ok := s.conns[id]
	if !ok {
		return ErrNotConnected
	}
	sess.readOnly = readOnly
	return nil
}

func (s *Sessions) Disconnect(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sess, ok := s.conns[id]
	if !ok {
		return nil
	}
	delete(s.conns, id)
	return sess.conn.Close()
}

func (s *Sessions) DisconnectAll() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var errs []error
	for id, sess := range s.conns {
		errs = append(errs, sess.conn.Close())
		delete(s.conns, id)
	}
	return errors.Join(errs...)
}
