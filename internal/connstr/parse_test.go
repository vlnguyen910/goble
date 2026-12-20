package connstr

import (
	"reflect"
	"testing"
)

// API mong đợi (bạn tự implement trong parse.go):
//
//	type ConnConfig struct {
//		Driver   string            // "postgres", "mysql", "sqlite"
//		User     string
//		Password string
//		Host     string
//		Port     int               // 0 = dùng cổng mặc định của driver
//		Database string            // với sqlite: đường dẫn file
//		Params   map[string]string // luôn khác nil, kể cả khi rỗng
//	}
//
//	func Parse(raw string) (ConnConfig, error)

func TestParse_Valid(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  ConnConfig
	}{
		{
			name:  "postgres đầy đủ thông tin",
			input: "postgres://owen:secret@localhost:5432/shop?sslmode=disable",
			want: ConnConfig{
				Driver: "postgres", User: "owen", Password: "secret",
				Host: "localhost", Port: 5432, Database: "shop",
				Params: map[string]string{"sslmode": "disable"},
			},
		},
		{
			name:  "postgres không có port, dùng mặc định",
			input: "postgres://owen:secret@localhost/shop",
			want: ConnConfig{
				Driver: "postgres", User: "owen", Password: "secret",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "mysql dạng URL",
			input: "mysql://owen:secret@localhost:3306/shop",
			want: ConnConfig{
				Driver: "mysql", User: "owen", Password: "secret",
				Host: "localhost", Port: 3306, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "mysql không có password",
			input: "mysql://owen@localhost/shop",
			want: ConnConfig{
				Driver: "mysql", User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "không có user và password",
			input: "postgres://localhost/shop",
			want: ConnConfig{
				Driver: "postgres", User: "", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "password có ký tự đặc biệt đã percent-encode",
			input: "postgres://owen:p%40ss%3Aword@localhost/shop",
			want: ConnConfig{
				Driver: "postgres", User: "owen", Password: "p@ss:word",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "nhiều query params",
			input: "postgres://owen@localhost/shop?sslmode=require&connect_timeout=10",
			want: ConnConfig{
				Driver: "postgres", User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{"sslmode": "require", "connect_timeout": "10"},
			},
		},
		{
			name:  "IPv6 host trong ngoặc vuông",
			input: "postgres://owen@[::1]:5432/shop",
			want: ConnConfig{
				Driver: "postgres", User: "owen", Password: "",
				Host: "::1", Port: 5432, Database: "shop",
				Params: map[string]string{},
			},
		},
		{
			name:  "sqlite đường dẫn tuyệt đối",
			input: "sqlite:///home/owen/data/app.db",
			want: ConnConfig{
				Driver: "sqlite", Host: "", Port: 0,
				Database: "/home/owen/data/app.db",
				Params:   map[string]string{},
			},
		},
		{
			name:  "chuỗi có khoảng trắng thừa ở đầu và cuối",
			input: "  postgres://owen@localhost/shop  ",
			want: ConnConfig{
				Driver: "postgres", User: "owen", Password: "",
				Host: "localhost", Port: 0, Database: "shop",
				Params: map[string]string{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q) trả về lỗi không mong đợi: %v", tt.input, err)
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
		{name: "chuỗi rỗng", input: ""},
		{name: "chỉ có khoảng trắng", input: "   "},
		{name: "scheme không hỗ trợ", input: "redis://localhost:6379/0"},
		{name: "thiếu scheme", input: "localhost:5432/shop"},
		{name: "port không phải số", input: "postgres://owen@localhost:abc/shop"},
		{name: "port vượt quá 65535", input: "postgres://owen@localhost:99999/shop"},
		{name: "percent-encoding sai trong password", input: "postgres://owen:p%zz@localhost/shop"},
		{name: "IPv6 thiếu ngoặc đóng", input: "postgres://owen@[::1/shop"},
		{name: "sqlite thiếu đường dẫn", input: "sqlite://"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Parse(tt.input); err == nil {
				t.Errorf("Parse(%q) lẽ ra phải trả về lỗi", tt.input)
			}
		})
	}
}
