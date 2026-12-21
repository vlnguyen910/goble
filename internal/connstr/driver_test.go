package connstr

import (
	"errors"
	"testing"
)

func TestParseDriver(t *testing.T) {
	for _, d := range []Driver{DriverPostgres, DriverMySQL, DriverSQLite} {
		got, err := ParseDriver(d.String())
		if err != nil {
			t.Fatalf("ParseDriver(%q): %v", d.String(), err)
		}
		if got != d {
			t.Errorf("ParseDriver(%q) = %v, want %v", d.String(), got, d)
		}
	}

	if _, err := ParseDriver("oracle"); !errors.Is(err, ErrUnsupportedScheme) {
		t.Errorf("got %v, want ErrUnsupportedScheme", err)
	}
}
