package connstr

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParse_Valid(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  ConnConfig
	}{
		{
			name:  "postgres with all fields",
			input: "postgres://owen:secret@localhost:5432/shop?sslmode=disable",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "secret",
				Host: "localhost", Port: 5432, Database: "shop",
				Params: map[string]string{"sslmode": "disable"},
			},
		},
		{
			name:  "postgres without port uses default",
			input: "postgres://owen:secret@localhost/shop",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "secret",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "postgresql alias",
			input: "postgresql://owen@localhost/shop",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "uppercase scheme is normalized",
			input: "POSTGRES://owen@localhost/shop",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "port at upper bound 65535",
			input: "postgres://owen@localhost:65535/shop",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "",
				Host: "localhost", Port: 65535, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "empty port after colon uses default",
			input: "postgres://owen@localhost:/shop",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "no database name",
			input: "postgres://owen@localhost",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "",
				Params: map[string]string{},
			},
		},
		{
			name:  "mysql URL form",
			input: "mysql://owen:secret@localhost:3306/shop",
			want: ConnConfig{
				Driver: DriverMySQL, User: "owen", Password: "secret",
				Host: "localhost", Port: 3306, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "mysql without password",
			input: "mysql://owen@localhost/shop",
			want: ConnConfig{
				Driver: DriverMySQL, User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "no user and no password",
			input: "postgres://localhost/shop",
			want: ConnConfig{
				Driver: DriverPostgres, User: "", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "empty password after colon",
			input: "postgres://owen:@localhost/shop",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "password with percent-encoded special characters",
			input: "postgres://owen:p%40ss%3Aword@localhost/shop",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "p@ss:word",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "user with percent-encoded special characters",
			input: "postgres://ow%40en:secret@localhost/shop",
			want: ConnConfig{
				Driver: DriverPostgres, User: "ow@en", Password: "secret",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "multiple query params",
			input: "postgres://owen@localhost/shop?sslmode=require&connect_timeout=10",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{"sslmode": "require", "connect_timeout": "10"},
			},
		},
		{
			name:  "query param with percent-encoded value",
			input: "postgres://owen@localhost/shop?application_name=my%20app",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{"application_name": "my app"},
			},
		},
		{
			name:  "query param without value",
			input: "postgres://owen@localhost/shop?readonly&sslmode=disable",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{"readonly": "", "sslmode": "disable"},
			},
		},
		{
			name:  "duplicate query param keeps the first value",
			input: "postgres://owen@localhost/shop?search_path=a&search_path=b",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{"search_path": "a"},
			},
		},
		{
			name:  "IPv6 host in brackets",
			input: "postgres://owen@[::1]:5432/shop",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "",
				Host: "::1", Port: 5432, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "sqlite absolute path",
			input: "sqlite:///home/owen/data/app.db",
			want: ConnConfig{
				Driver: DriverSQLite, Host: "", Port: 0,
				Database: "/home/owen/data/app.db",
				Params:   map[string]string{},
			},
		},
		{
			name:  "sqlite in-memory database",
			input: "sqlite:///:memory:",
			want: ConnConfig{
				Driver: DriverSQLite, Host: "", Port: 0,
				Database: ":memory:",
				Params:   map[string]string{},
			},
		},
		{
			name:  "sqlite with query params",
			input: "sqlite:///home/owen/data/app.db?mode=ro",
			want: ConnConfig{
				Driver: DriverSQLite, Host: "", Port: 0,
				Database: "/home/owen/data/app.db",
				Params:   map[string]string{"mode": "ro"},
			},
		},
		{
			name:  "leading and trailing whitespace is trimmed",
			input: "  postgres://owen@localhost/shop  ",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q) returned unexpected error: %v", tt.input, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse(%q)\n got:  %+v\n want: %+v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParse_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"empty string", "", ErrEmptyConnString},
		{"only whitespace", "   ", ErrEmptyConnString},

		// Scheme
		{"unsupported scheme", "redis://localhost:6379/0", ErrUnsupportedScheme},
		{"host:port without scheme is read as a scheme", "localhost:5432/shop", ErrUnsupportedScheme},
		{"empty scheme", "//localhost/shop", ErrUnsupportedScheme},
		{"plain file path without scheme", "/var/data/app.db", ErrUnsupportedScheme},

		{"non-numeric port", "postgres://owen@localhost:abc/shop", ErrInvalidURL},
		{"port greater than 65535", "postgres://owen@localhost:99999/shop", ErrInvalidPort},
		{"port zero", "postgres://owen@localhost:0/shop", ErrInvalidPort},

		// URL Syntax
		{"malformed percent-encoding in password", "postgres://owen:p%zz@localhost/shop", ErrInvalidURL},
		{"IPv6 host missing closing bracket", "postgres://owen@[::1/shop", ErrInvalidURL},

		// SQLite
		{"sqlite without path", "sqlite://", ErrSQLiteMissingPath},
		{"sqlite with root path only", "sqlite:///", ErrSQLiteMissingPath},
		{"sqlite with relative-looking host", "sqlite://./app.db", ErrSQLiteHost},
		{"sqlite with named host", "sqlite://localhost/app.db", ErrSQLiteHost},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.input)
			if err == nil {
				t.Fatalf("Parse(%q) expected an error, got nil", tt.input)
			}
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Parse(%q) error = %v, want errors.Is(%v)", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestParse_ErrorDoesNotLeakPassword(t *testing.T) {
	const secret = "s3cr3t"

	inputs := []struct {
		name  string
		input string
	}{
		{"malformed percent-encoding", "postgres://owen:" + secret + "%zz@localhost/shop"},
		{"half-typed password", "postgres://owen:" + secret},
		{"invalid port", "postgres://owen:" + secret + "@localhost:99999/shop"},
		{"non-numeric port", "postgres://owen:" + secret + "@localhost:abc/shop"},
		{"unsupported scheme", "redis://owen:" + secret + "@localhost:6379/0"},
		{"sqlite with host", "sqlite://owen:" + secret + "@localhost/app.db"},
	}

	for _, tt := range inputs {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.input)
			if err == nil {
				t.Fatalf("Parse(%q) expected an error, got nil", tt.input)
			}
			if strings.Contains(err.Error(), secret) {
				t.Errorf("error message leaks the password: %q", err.Error())
			}
		})
	}
}

func TestDriver_String(t *testing.T) {
	tests := []struct {
		driver Driver
		want   string
	}{
		{DriverPostgres, "postgres"},
		{DriverMySQL, "mysql"},
		{DriverSQLite, "sqlite"},
		{DriverUnknown, "unknown"},
		{Driver(99), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.driver.String(); got != tt.want {
				t.Errorf("Driver(%d).String() = %q, want %q", int(tt.driver), got, tt.want)
			}
		})
	}
}
