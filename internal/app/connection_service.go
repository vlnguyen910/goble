package app

import (
	"context"
	"crypto/rand"
	"errors"

	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
	"github.com/vlnguyen910/goble/internal/storage"
)

type ConnForm struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Driver   string            `json:"driver"`
	Host     string            `json:"host"`
	Port     int               `json:"port"`
	User     string            `json:"user"`
	Password string            `json:"password"`
	Database string            `json:"database"`
	Params   map[string]string `json:"params"`
	Color    string            `json:"color"`
	Env      string            `json:"env"`

	AskPassword bool `json:"ask_password"`
}

type ConnectionService struct {
	store    *storage.Store
	queries  *storage.QueryStore
	sessions *Sessions
}

func NewConnectionService(s *storage.Store, q *storage.QueryStore, p *Sessions) *ConnectionService {
	return &ConnectionService{store: s, queries: q, sessions: p}
}

func (s *ConnectionService) List() ([]storage.SavedConn, error) {
	return s.store.List()
}

func (s *ConnectionService) ParseURL(url string) (ConnForm, error) {
	cfg, err := connstr.Parse(url)
	if err != nil {
		return ConnForm{}, err
	}
	return ConnForm{
		Driver:   cfg.Driver.String(),
		Host:     cfg.Host,
		Port:     cfg.Port,
		User:     cfg.User,
		Password: cfg.Password,
		Database: cfg.Database,
		Params:   cfg.Params,
	}, nil
}

func (s *ConnectionService) Test(ctx context.Context, f ConnForm) error {
	cfg, err := s.resolve(f)
	if err != nil {
		return err
	}

	conn, err := db.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer conn.Close()

	return conn.Ping(ctx)
}

func (s *ConnectionService) Connect(ctx context.Context, f ConnForm) (string, error) {
	cfg, err := s.resolve(f)
	if err != nil {
		return "", err
	}

	id := f.ID
	if id == "" {
		id = "unsaved-" + rand.Text()
	}
	if err := s.sessions.ConnectWith(ctx, id, cfg, f.Env == storage.EnvProduction); err != nil {
		return "", err
	}
	return id, nil
}

func (s *ConnectionService) SetReadOnly(id string, readOnly bool) error {
	return s.sessions.SetReadOnly(id, readOnly)
}

func (s *ConnectionService) Disconnect(id string) error {
	return s.sessions.Disconnect(id)
}

func (s *ConnectionService) Save(f ConnForm) (storage.SavedConn, error) {
	if f.Name == "" {
		return storage.SavedConn{}, errors.New("name is required")
	}

	resolve := s.resolve
	if f.AskPassword {
		resolve = ConnForm.config
	}
	cfg, err := resolve(f)
	if err != nil {
		return storage.SavedConn{}, err
	}

	conn, pw := storage.FromConfig(f.Name, cfg)
	conn.ID = f.ID
	conn.Color = f.Color
	conn.Env = f.Env
	conn.AskPassword = f.AskPassword
	savedConn, err := s.store.Save(conn, pw)
	if err != nil {
		return storage.SavedConn{}, err
	}
	if err := s.sessions.Disconnect(savedConn.ID); err != nil {
		return storage.SavedConn{}, err
	}
	return savedConn, nil
}

func (s *ConnectionService) Delete(id string) error {
	if err := s.sessions.Disconnect(id); err != nil {
		return err
	}
	if err := s.store.Delete(id); err != nil {
		return err
	}
	return s.queries.DeleteForConn(id)
}

func (s *ConnectionService) resolve(f ConnForm) (connstr.ConnConfig, error) {
	cfg, err := f.config()
	if err != nil || f.ID == "" || f.Password != "" {
		return cfg, err
	}
	saved, err := s.store.Config(f.ID)
	if err != nil {
		return connstr.ConnConfig{}, err
	}
	cfg.Password = saved.Password
	return cfg, nil
}

func (f ConnForm) config() (connstr.ConnConfig, error) {
	d, err := connstr.ParseDriver(f.Driver)
	if err != nil {
		return connstr.ConnConfig{}, err
	}
	return connstr.ConnConfig{
		Driver:   d,
		Host:     f.Host,
		Port:     f.Port,
		User:     f.User,
		Password: f.Password,
		Database: f.Database,
		Params:   f.Params,
	}, nil
}
