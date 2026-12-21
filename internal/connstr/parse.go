package connstr

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

var (
	ErrEmptyConnString   = errors.New("connection string is empty")
	ErrInvalidURL        = errors.New("invalid connection string")
	ErrUnsupportedScheme = errors.New("unsupported scheme")
	ErrInvalidPort       = errors.New("invalid port")
	ErrSQLiteHost        = errors.New("sqlite: host must be empty")
	ErrSQLiteMissingPath = errors.New("sqlite: missing file path")
)

const sqliteMemoryPath = "/:memory:"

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
		return ConnConfig{}, ErrEmptyConnString
	}

	u, err := url.Parse(raw)
	if err != nil {
		// *url.Error chứa nguyên URL (kể cả password), nên chỉ giữ lại phần Err.
		if urlErr, ok := errors.AsType[*url.Error](err); ok {
			err = urlErr.Err
		}
		return ConnConfig{}, fmt.Errorf("%w: %v", ErrInvalidURL, err)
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
		database, err := sqliteDatabase(u)
		if err != nil {
			return ConnConfig{}, err
		}
		cfg.Database = database
	} else {
		cfg.Database = strings.TrimPrefix(u.Path, "/")
	}
	return cfg, nil
}

// sqliteDatabase lấy đường dẫn file từ URL. Host phải rỗng, vì file nằm
// trên máy local và đường dẫn được viết sau "sqlite://" (xem sqlite:///abs/path).
func sqliteDatabase(u *url.URL) (string, error) {
	if u.Host != "" {
		return "", ErrSQLiteHost
	}
	if u.Path == "" || u.Path == "/" {
		return "", ErrSQLiteMissingPath
	}
	// Dấu "/" đầu của "/:memory:" chỉ là cú pháp URL; SQLite cần tên ":memory:".
	if u.Path == sqliteMemoryPath {
		return ":memory:", nil
	}
	return u.Path, nil
}

// parsePort trả về 0 khi port rỗng (dùng cổng mặc định của driver).
// Port 0 viết tường minh bị từ chối vì 0 đã mang nghĩa "mặc định".
func parsePort(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	p, err := strconv.ParseUint(s, 10, 16)
	if err != nil || p == 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidPort, s)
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

func driverFromScheme(scheme string) (Driver, error) {
	switch scheme {
	case "postgres", "postgresql":
		return DriverPostgres, nil
	case "mysql":
		return DriverMySQL, nil
	case "sqlite":
		return DriverSQLite, nil
	default:
		return DriverUnknown, fmt.Errorf("%w: %q", ErrUnsupportedScheme, scheme)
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
		return "unknown"
	}
}
