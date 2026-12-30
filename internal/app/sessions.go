package app

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
)

var ErrNotConnected = errors.New("not connected")

type session struct {
	conn     db.Conn
	readOnly bool
	tabs     map[string]*queryTab
}

func (s *session) close() error {
	var errs []error
	for _, tab := range s.tabs {
		errs = append(errs, tab.close())
	}
	return errors.Join(append(errs, s.conn.Close())...)
}

type Sessions struct {
	log   *slog.Logger
	mu    sync.Mutex
	conns map[string]*session
}

func NewSessions(log *slog.Logger) *Sessions {
	return &Sessions{log: log, conns: map[string]*session{}}
}

func (s *Sessions) Get(id string) (db.Conn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sess, ok := s.conns[id]
	if !ok {
		return nil, ErrNotConnected
	}
	return sess.conn, nil
}

func (s *Sessions) Connect(ctx context.Context, id string, cfg connstr.ConnConfig, readOnly bool) error {
	start := time.Now()
	conn, err := db.Open(ctx, cfg)
	if err != nil {
		return err
	}
	s.log.Info("connected", "conn", id, "driver", cfg.Driver.String(), "took", time.Since(start).Round(time.Millisecond))

	s.mu.Lock()
	old := s.conns[id]
	s.conns[id] = &session{conn: conn, readOnly: readOnly}
	s.mu.Unlock()

	if old != nil {
		return old.close()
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
	sess, ok := s.conns[id]
	delete(s.conns, id)
	s.mu.Unlock()

	if !ok {
		return nil
	}
	s.log.Info("disconnected", "conn", id)
	return sess.close()
}

func (s *Sessions) tab(id, tabID string, create bool) *queryTab {
	s.mu.Lock()
	defer s.mu.Unlock()

	sess, ok := s.conns[id]
	if !ok {
		return nil
	}
	tab := sess.tabs[tabID]
	if tab == nil && create {
		tab = &queryTab{}
		if sess.tabs == nil {
			sess.tabs = map[string]*queryTab{}
		}
		sess.tabs[tabID] = tab
	}
	return tab
}

func (s *Sessions) removeTab(id, tabID string) *queryTab {
	s.mu.Lock()
	defer s.mu.Unlock()

	sess, ok := s.conns[id]
	if !ok {
		return nil
	}
	tab := sess.tabs[tabID]
	delete(sess.tabs, tabID)
	return tab
}

func (s *Sessions) DisconnectAll() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var errs []error
	for id, sess := range s.conns {
		errs = append(errs, sess.close())
		delete(s.conns, id)
	}
	return errors.Join(errs...)
}
