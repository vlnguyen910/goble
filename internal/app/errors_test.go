package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"testing"

	"github.com/vlnguyen910/goble/internal/app"
	"github.com/vlnguyen910/goble/internal/connstr"
	"github.com/vlnguyen910/goble/internal/db"
	"github.com/vlnguyen910/goble/internal/storage"
)

func TestMarshalError(t *testing.T) {
	marshal := app.MarshalError(slog.New(slog.DiscardHandler))
	tests := []struct {
		name string
		err  error
		code string
	}{
		{"Sentinel", app.ErrNotConnected, "not_connected"},
		{"Wrapped", fmt.Errorf("storage: connection x: %w", storage.ErrPasswordRequired), "password_required"},
		{"ConnString", fmt.Errorf("%w: bad", connstr.ErrInvalidURL), "conn_string_invalid"},
		{"Network", fmt.Errorf("open postgres: %w", &net.OpError{Op: "dial", Err: errors.New("connection refused")}), "unreachable"},
		{"Timeout", fmt.Errorf("ping: %w", context.DeadlineExceeded), "timeout"},
		{"Unknown", errors.New("boom"), "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got struct {
				Code   string `json:"code"`
				Detail string `json:"detail"`
			}
			if err := json.Unmarshal(marshal(tt.err), &got); err != nil {
				t.Fatal(err)
			}
			if got.Code != tt.code {
				t.Errorf("code = %q, want %q", got.Code, tt.code)
			}
			if got.Detail != tt.err.Error() {
				t.Errorf("detail = %q, want %q", got.Detail, tt.err.Error())
			}
		})
	}
}

func TestMarshalErrorFromDriver(t *testing.T) {
	e := newEnv(t)
	id := e.seed(t)
	_, err := e.dbs.ApplyChanges(context.Background(), id, "main", "users", []db.Change{
		{Kind: db.ChangeUpdate, Key: map[string]string{"id": "2"}, Values: map[string]*string{"name": nil}},
	})
	if err == nil {
		t.Fatal("expected an error")
	}
	var got struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(app.MarshalError(slog.New(slog.DiscardHandler))(err), &got); err != nil {
		t.Fatal(err)
	}
	if got.Code != "not_null_violation" {
		t.Errorf("code = %q, want not_null_violation (err: %v)", got.Code, err)
	}
}
