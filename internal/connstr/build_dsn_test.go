package connstr

import (
	"errors"
	"testing"
)

func TestConnConfig_DSN(t *testing.T) {
	tests := []struct {
		name string
		cfg  ConnConfig
		want string
	}{
		{
			name: "postgres with all fields",
			cfg: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "secret",
				Host: "localhost", Port: 5432, Database: "shop",
				Params: map[string]string{"sslmode": "disable"},
			},
			want: "postgres://owen:secret@localhost:5432/shop?sslmode=disable",
		},
		{
			name: "postgres port 0 falls back to 5432",
			cfg: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "secret",
				Host: "localhost", Database: "shop", Params: map[string]string{},
			},
			want: "postgres://owen:secret@localhost:5432/shop",
		},
		{
			name: "postgres custom port",
			cfg: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "secret",
				Host: "db.example.com", Port: 6543, Database: "shop",
				Params: map[string]string{},
			},
			want: "postgres://owen:secret@db.example.com:6543/shop",
		},
		{
			name: "postgres without password",
			cfg: ConnConfig{
				Driver: DriverPostgres, User: "owen",
				Host: "localhost", Database: "shop", Params: map[string]string{},
			},
			want: "postgres://owen@localhost:5432/shop",
		},
		{
			name: "postgres without user",
			cfg: ConnConfig{
				Driver: DriverPostgres,
				Host:   "localhost", Database: "shop", Params: map[string]string{},
			},
			want: "postgres://localhost:5432/shop",
		},
		{
			name: "postgres special characters in user and password are percent-encoded",
			cfg: ConnConfig{
				Driver: DriverPostgres, User: "ow@en", Password: "p@ss:w/rd",
				Host: "localhost", Database: "shop", Params: map[string]string{},
			},
			want: "postgres://ow%40en:p%40ss%3Aw%2Frd@localhost:5432/shop",
		},
		{
			name: "postgres params are sorted by key and encoded",
			cfg: ConnConfig{
				Driver: DriverPostgres, User: "owen",
				Host: "localhost", Database: "shop",
				Params: map[string]string{
					"sslmode":          "require",
					"connect_timeout":  "10",
					"application_name": "my app",
				},
			},
			want: "postgres://owen@localhost:5432/shop?application_name=my+app&connect_timeout=10&sslmode=require",
		},
		{
			name: "postgres nil params",
			cfg: ConnConfig{
				Driver: DriverPostgres, User: "owen",
				Host: "localhost", Database: "shop",
			},
			want: "postgres://owen@localhost:5432/shop",
		},
		{
			name: "postgres IPv6 host keeps brackets",
			cfg: ConnConfig{
				Driver: DriverPostgres, User: "owen",
				Host: "::1", Port: 5432, Database: "shop", Params: map[string]string{},
			},
			want: "postgres://owen@[::1]:5432/shop",
		},
		{
			name: "postgres without database",
			cfg: ConnConfig{
				Driver: DriverPostgres, User: "owen",
				Host: "localhost", Params: map[string]string{},
			},
			want: "postgres://owen@localhost:5432",
		},
		{
			name: "postgres database name with space is path-encoded",
			cfg: ConnConfig{
				Driver: DriverPostgres, User: "owen",
				Host: "localhost", Database: "my db", Params: map[string]string{},
			},
			want: "postgres://owen@localhost:5432/my%20db",
		},
		{
			name: "mysql with all fields",
			cfg: ConnConfig{
				Driver: DriverMySQL, User: "owen", Password: "secret",
				Host: "localhost", Port: 3306, Database: "shop",
				Params: map[string]string{"charset": "utf8mb4"},
			},
			want: "owen:secret@tcp(localhost:3306)/shop?charset=utf8mb4",
		},
		{
			name: "mysql port 0 falls back to 3306",
			cfg: ConnConfig{
				Driver: DriverMySQL, User: "owen", Password: "secret",
				Host: "localhost", Database: "shop", Params: map[string]string{},
			},
			want: "owen:secret@tcp(localhost:3306)/shop",
		},
		{
			name: "mysql without password",
			cfg: ConnConfig{
				Driver: DriverMySQL, User: "owen",
				Host: "localhost", Database: "shop", Params: map[string]string{},
			},
			want: "owen@tcp(localhost:3306)/shop",
		},
		{
			name: "mysql without user",
			cfg: ConnConfig{
				Driver: DriverMySQL,
				Host:   "localhost", Database: "shop", Params: map[string]string{},
			},
			want: "tcp(localhost:3306)/shop",
		},
		{
			name: "mysql password is written raw, not percent-encoded",
			cfg: ConnConfig{
				Driver: DriverMySQL, User: "owen", Password: "p@ss:w/rd",
				Host: "localhost", Database: "shop", Params: map[string]string{},
			},
			want: "owen:p@ss:w/rd@tcp(localhost:3306)/shop",
		},
		{
			name: "mysql IPv6 host keeps brackets",
			cfg: ConnConfig{
				Driver: DriverMySQL, User: "owen",
				Host: "::1", Port: 3306, Database: "shop", Params: map[string]string{},
			},
			want: "owen@tcp([::1]:3306)/shop",
		},
		{
			name: "mysql without database keeps trailing slash",
			cfg: ConnConfig{
				Driver: DriverMySQL, User: "owen",
				Host: "localhost", Params: map[string]string{},
			},
			want: "owen@tcp(localhost:3306)/",
		},
		{
			name: "sqlite absolute path",
			cfg: ConnConfig{
				Driver: DriverSQLite, Database: "/home/owen/data/app.db",
				Params: map[string]string{},
			},
			want: "/home/owen/data/app.db",
		},
		{
			name: "sqlite in-memory",
			cfg: ConnConfig{
				Driver: DriverSQLite, Database: ":memory:",
				Params: map[string]string{},
			},
			want: ":memory:",
		},
		{
			name: "sqlite with params",
			cfg: ConnConfig{
				Driver: DriverSQLite, Database: "/home/owen/data/app.db",
				Params: map[string]string{"mode": "ro"},
			},
			want: "/home/owen/data/app.db?mode=ro",
		},
		{
			name: "sqlite path with space is not encoded",
			cfg: ConnConfig{
				Driver: DriverSQLite, Database: "/home/owen/my data/app.db",
				Params: map[string]string{},
			},
			want: "/home/owen/my data/app.db",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.cfg.DSN()
			if err != nil {
				t.Fatalf("DSN() returned unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("DSN()\n got:  %q\n want: %q", got, tt.want)
			}
		})
	}
}

func TestConnConfig_DSN_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		cfg     ConnConfig
		wantErr error
	}{
		{"zero value config", ConnConfig{}, ErrUnsupportedDriver},
		{"unknown driver", ConnConfig{Driver: DriverUnknown, Host: "localhost"}, ErrUnsupportedDriver},
		{"driver value out of range", ConnConfig{Driver: Driver(99), Host: "localhost"}, ErrUnsupportedDriver},
		{"postgres without host", ConnConfig{Driver: DriverPostgres, User: "owen", Database: "shop"}, ErrMissingHost},
		{"mysql without host", ConnConfig{Driver: DriverMySQL, User: "owen", Database: "shop"}, ErrMissingHost},
		{"postgres port above 65535", ConnConfig{Driver: DriverPostgres, Host: "localhost", Port: 70000}, ErrInvalidPort},
		{"mysql negative port", ConnConfig{Driver: DriverMySQL, Host: "localhost", Port: -1}, ErrInvalidPort},
		{"sqlite without database", ConnConfig{Driver: DriverSQLite}, ErrSQLiteMissingPath},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.cfg.DSN()
			if err == nil {
				t.Fatalf("DSN() expected an error, got %q", got)
			}
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("DSN() error = %v, want errors.Is(%v)", err, tt.wantErr)
			}
		})
	}
}

func TestParseThenDSN(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "postgres URL is normalized with explicit default port",
			input: "postgres://owen:p%40ss@localhost/shop?sslmode=disable",
			want:  "postgres://owen:p%40ss@localhost:5432/shop?sslmode=disable",
		},
		{
			name:  "postgresql alias becomes postgres",
			input: "postgresql://owen@localhost:5432/shop",
			want:  "postgres://owen@localhost:5432/shop",
		},
		{
			name:  "mysql URL becomes go-sql-driver DSN",
			input: "mysql://owen:secret@localhost/shop",
			want:  "owen:secret@tcp(localhost:3306)/shop",
		},
		{
			name:  "mysql URL with encoded password is decoded in DSN",
			input: "mysql://owen:p%40ss%3Aword@localhost/shop",
			want:  "owen:p@ss:word@tcp(localhost:3306)/shop",
		},
		{
			name:  "sqlite in-memory",
			input: "sqlite:///:memory:",
			want:  ":memory:",
		},
		{
			name:  "sqlite file with params",
			input: "sqlite:///home/owen/data/app.db?mode=ro",
			want:  "/home/owen/data/app.db?mode=ro",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q) returned unexpected error: %v", tt.input, err)
			}
			got, err := cfg.DSN()
			if err != nil {
				t.Fatalf("DSN() returned unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Parse(%q).DSN()\n got:  %q\n want: %q", tt.input, got, tt.want)
			}
		})
	}
}
