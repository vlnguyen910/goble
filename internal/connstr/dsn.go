package connstr

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

var (
	ErrUnsupportedDriver = errors.New("unsupported driver")
	ErrMissingHost       = errors.New("missing host")
)

var defaultPorts = map[Driver]int{
	DriverPostgres: 5432,
	DriverMySQL:    3306,
}

func (c ConnConfig) DSN() (string, error) {
	switch c.Driver {
	case DriverPostgres:
		return postgresDSN(c)
	case DriverMySQL:
		return mysqlDSN(c)
	case DriverSQLite:
		return sqliteDSN(c)
	default:
		return "", fmt.Errorf("%w: %v", ErrUnsupportedDriver, c.Driver)
	}
}

func postgresDSN(c ConnConfig) (string, error) {
	host, err := hostPort(c)
	if err != nil {
		return "", err
	}

	u := url.URL{
		Scheme:   "postgres",
		Host:     host,
		RawQuery: encodeParams(c.Params),
	}
	switch {
	case c.User != "" && c.Password != "":
		u.User = url.UserPassword(c.User, c.Password)
	case c.User != "":
		u.User = url.User(c.User)
	}
	if c.Database != "" {
		u.Path = "/" + c.Database
	}
	return u.String(), nil
}

func mysqlDSN(c ConnConfig) (string, error) {
	host, err := hostPort(c)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	if c.User != "" || c.Password != "" {
		b.WriteString(c.User)
		if c.Password != "" {
			b.WriteByte(':')
			b.WriteString(c.Password)
		}
		b.WriteByte('@')
	}
	fmt.Fprintf(&b, "tcp(%s)/%s", host, c.Database)
	if q := encodeParams(c.Params); q != "" {
		b.WriteByte('?')
		b.WriteString(q)
	}
	return b.String(), nil
}

func sqliteDSN(c ConnConfig) (string, error) {
	if c.Database == "" {
		return "", ErrSQLiteMissingPath
	}
	if q := encodeParams(c.Params); q != "" {
		return c.Database + "?" + q, nil
	}
	return c.Database, nil
}

func hostPort(c ConnConfig) (string, error) {
	if c.Host == "" {
		return "", ErrMissingHost
	}
	port := c.Port
	if port == 0 {
		port = defaultPorts[c.Driver]
	}
	if port < 1 || port > 65535 {
		return "", fmt.Errorf("%w: %d", ErrInvalidPort, c.Port)
	}
	return net.JoinHostPort(c.Host, strconv.Itoa(port)), nil
}

func encodeParams(params map[string]string) string {
	q := make(url.Values, len(params))
	for key, values := range params {
		q.Set(key, values)
	}
	return q.Encode()
}
