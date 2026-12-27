package storage

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/keychain"
)

var (
	ErrNotFound         = errors.New("connection not found")
	ErrPasswordRequired = errors.New("password required")
)

const EnvProduction = "production"

type SavedConn struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Driver   string            `json:"driver"`
	Host     string            `json:"host,omitempty"`
	Port     int               `json:"port,omitempty"`
	User     string            `json:"user,omitempty"`
	Database string            `json:"database,omitempty"`
	Params   map[string]string `json:"params,omitempty"`
	Color    string            `json:"color,omitempty"`
	Env      string            `json:"env,omitempty"`

	HasPassword bool `json:"has_password,omitempty"`
	AskPassword bool `json:"ask_password,omitempty"`
}

type Store struct {
	mu      sync.Mutex
	path    string
	secrets keychain.Store
}

func New(path string, secrets keychain.Store) *Store {
	return &Store{path: path, secrets: secrets}
}

func FromConfig(name string, cfg connstr.ConnConfig) (SavedConn, string) {
	return SavedConn{
		Name:     name,
		Driver:   cfg.Driver.String(),
		Host:     cfg.Host,
		Port:     cfg.Port,
		User:     cfg.User,
		Database: cfg.Database,
		Params:   cfg.Params,
	}, cfg.Password
}

func (s *Store) List() ([]SavedConn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

func (s *Store) Save(c SavedConn, password string) (SavedConn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if c.ID == "" {
		id, err := newID()
		if err != nil {
			return SavedConn{}, err
		}
		c.ID = id
	}

	conns, err := s.load()
	if err != nil {
		return SavedConn{}, err
	}

	i := indexOf(conns, c.ID)
	hadPassword := i >= 0 && conns[i].HasPassword
	c.HasPassword = password != "" && !c.AskPassword
	switch {
	case c.HasPassword:
		err = s.secrets.Set(c.ID, password)
	case hadPassword:
		err = s.secrets.Delete(c.ID)
	}
	if err != nil {
		return SavedConn{}, fmt.Errorf("storage: save secret: %w", err)
	}

	if i >= 0 {
		conns[i] = c
	} else {
		conns = append(conns, c)
	}
	if err := s.write(conns); err != nil {
		return SavedConn{}, err
	}
	return c, nil
}

func (s *Store) Get(id string) (SavedConn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	conns, err := s.load()
	if err != nil {
		return SavedConn{}, err
	}
	i := indexOf(conns, id)
	if i < 0 {
		return SavedConn{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	return conns[i], nil
}

func (s *Store) Config(id string) (connstr.ConnConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	conns, err := s.load()
	if err != nil {
		return connstr.ConnConfig{}, err
	}
	i := indexOf(conns, id)
	if i < 0 {
		return connstr.ConnConfig{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	c := conns[i]
	if c.AskPassword {
		return connstr.ConnConfig{}, fmt.Errorf("%w: %s", ErrPasswordRequired, c.Name)
	}

	driver, err := connstr.ParseDriver(c.Driver)
	if err != nil {
		return connstr.ConnConfig{}, fmt.Errorf("storage: connection %s: %w", id, err)
	}

	var password string
	if c.HasPassword {
		password, err = s.secrets.Get(id)
		if err != nil && !errors.Is(err, keychain.ErrNotFound) {
			return connstr.ConnConfig{}, fmt.Errorf("storage: read secret: %w", err)
		}
	}

	return connstr.ConnConfig{
		Driver:   driver,
		User:     c.User,
		Password: password,
		Host:     c.Host,
		Port:     c.Port,
		Database: c.Database,
		Params:   c.Params,
	}, nil
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	conns, err := s.load()
	if err != nil {
		return err
	}
	i := indexOf(conns, id)
	if i < 0 {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	hadPassword := conns[i].HasPassword

	if err := s.write(slices.Delete(conns, i, i+1)); err != nil {
		return err
	}
	if hadPassword {
		if err := s.secrets.Delete(id); err != nil {
			return fmt.Errorf("storage: delete secret: %w", err)
		}
	}
	return nil
}

func (s *Store) load() ([]SavedConn, error) { return readList[SavedConn](s.path) }

func (s *Store) write(conns []SavedConn) error { return writeList(s.path, conns) }

func indexOf(conns []SavedConn, id string) int {
	return slices.IndexFunc(conns, func(c SavedConn) bool { return c.ID == id })
}

func newID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("storage: generate id: %w", err)
	}
	return hex.EncodeToString(b), nil
}
