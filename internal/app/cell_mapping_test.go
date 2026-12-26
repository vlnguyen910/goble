package app

import (
	"database/sql/driver"
	"reflect"
	"testing"
	"time"
)

type decimal string

func (d decimal) Value() (driver.Value, error) { return string(d), nil }

func TestToCell(t *testing.T) {
	ts := time.Date(2026, 12, 23, 9, 30, 0, 123000000, time.UTC)

	tests := []struct {
		name string
		in   any
		want any
	}{
		{"nil", nil, nil},
		{"string", "hello", "hello"},
		{"empty string", "", ""},
		{"bytes", []byte{0x01, 0x02, 0x03}, Binary{Kind: "binary", Size: 3}},
		{"empty bytes", []byte{}, Binary{Kind: "binary", Size: 0}},
		{"int64 beyond 2^53", int64(9007199254740993), "9007199254740993"},
		{"float64", 1.5, "1.5"},
		{"bool", true, "true"},
		{"time", ts, "2026-12-23T09:30:00.123Z"},
		{"uuid", [16]byte{0x55, 0x0e, 0x84, 0x00, 0xe2, 0x9b, 0x41, 0xd4, 0xa7, 0x16, 0x44, 0x66, 0x55, 0x44, 0x00, 0x00}, "550e8400-e29b-41d4-a716-446655440000"},
		{"valuer", decimal("12345678901234567890.0001"), "12345678901234567890.0001"},
		{"json object", map[string]any{"a": float64(1)}, `{"a":1}`},
		{"json array", []any{float64(1), "x", nil}, `[1,"x",null]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := toCell(tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("toCell(%#v) = %#v, want %#v", tt.in, got, tt.want)
			}
		})
	}
}
