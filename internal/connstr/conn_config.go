package connstr

import (
	"fmt"
)

type Driver int

const (
	DriverUnknown Driver = iota
	DriverPostgres
	DriverMySQL
	DriverSQLite
)

func ParseDriver(scheme string) (Driver, error) {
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

type ConnConfig struct {
	Driver   Driver
	User     string
	Password string
	Host     string
	Port     int
	Database string
	Params   map[string]string
}
