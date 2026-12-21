package connstr

import (
	"reflect"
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
			name:  "port at upper bound 65535",
			input: "postgres://owen@localhost:65535/shop",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "",
				Host: "localhost", Port: 65535, Database: "shop",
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
			name:  "password with percent-encoded special characters",
			input: "postgres://owen:p%40ss%3Aword@localhost/shop",
			want: ConnConfig{
				Driver: DriverPostgres, User: "owen", Password: "p@ss:word",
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
		name  string
		input string
	}{
		{name: "empty string", input: ""},
		{name: "only whitespace", input: "   "},
		{name: "unsupported scheme", input: "redis://localhost:6379/0"},
		{name: "missing scheme", input: "localhost:5432/shop"},
		{name: "non-numeric port", input: "postgres://owen@localhost:abc/shop"},
		{name: "port greater than 65535", input: "postgres://owen@localhost:99999/shop"},
		{name: "malformed percent-encoding in password", input: "postgres://owen:p%zz@localhost/shop"},
		{name: "IPv6 host missing closing bracket", input: "postgres://owen@[::1/shop"},
		{name: "sqlite without path", input: "sqlite://"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Parse(tt.input); err == nil {
				t.Errorf("Parse(%q) expected an error, got nil", tt.input)
			}
		})
	}
}
