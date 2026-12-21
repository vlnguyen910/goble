package connstr

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type Driver int

const (
	DriverUnknown Driver = iota
	DriverPostgres
	DriverMySQL
	DriverSQLite
)

type ConnConfig struct {
	Driver   Driver
	User     string
	Password string
	Host     string
	Port     int
	Database string
	Params   map[string]string
}

func Parse(raw string) (ConnConfig, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ConnConfig{}, errors.New("connection string is empty")
	}

	u, err := url.Parse(raw)
	if err != nil {
		return ConnConfig{}, fmt.Errorf("parse connection string: %w", err)
	}

	driver, err := driverFromScheme(u.Scheme)
	if err != nil {
		return ConnConfig{}, err
	}

	port, err := parsePort(u.Port())
	if err != nil {
		return ConnConfig{}, err
	}

	cfg := ConnConfig{
		Driver: driver,
		Host:   u.Hostname(),
		Port:   port,
		Params: parseParams(u.Query()),
	}
	cfg.User = u.User.Username()
	cfg.Password, _ = u.User.Password()

	if driver == DriverSQLite {
		if u.Path == "" {
			return ConnConfig{}, errors.New("sqlite: missing file path")
		}
		cfg.Database = u.Path
	} else {
		cfg.Database = strings.TrimPrefix(u.Path, "/")
	}
	return cfg, nil
}

func parsePort(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	p, err := strconv.ParseUint(s, 10, 16)
	if err != nil {
		return 0, fmt.Errorf("invalid port %q: %w ", s, err)
	}
	return int(p), nil
}

func parseParams(q url.Values) map[string]string {
	params := make(map[string]string, len(q))
	for key := range q {
		params[key] = q.Get(key)
	}
	return params
}

func driverFromScheme(sheme string) (Driver, error) {
	switch sheme {
	case "postgres", "postgresql":
		return DriverPostgres, nil
	case "mysql":
		return DriverMySQL, nil
	case "sqlite":
		return DriverSQLite, nil
	default:
		return DriverUnknown, fmt.Errorf("unsupported scheme %q", sheme)
	}
}

func (d Driver) String() string {
	switch d {
	case DriverPostgres:
		return "postgres"
	case DriverMySQL:
		return "mysql"
	case DriverSQLite:
		return "sqlite"
	default:
		return "unknow"
	}
}
