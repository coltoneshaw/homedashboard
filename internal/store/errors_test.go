package store_test

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// TestSchemaRefusalsBecomeStoreErrors runs SQL the service layer should have
// caught and checks what comes out: a store sentinel or an opaque error,
// never a driver type, and no constraint name in the answer's message that a
// client could read (kit.Fail sends a fixed sentence).
func TestSchemaRefusalsBecomeStoreErrors(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	foundationPerson(t, db, "Ada", "parent", 0)

	tests := []struct {
		name   string
		sql    string
		args   []any
		is     error  // nil: opaque
		detail string // opaque: what the log line must carry
		absent string // opaque: what the log line must not carry
	}{
		{"check", `INSERT INTO people (name, initial, color, role) VALUES ('X', 'X', $1, 'parent')`, []any{"red"}, store.ErrInvalid, "", ""},
		{"not null", `INSERT INTO people (name, initial, color, role) VALUES ('Y', 'Y', NULL, 'parent')`, nil, nil, "SQLSTATE 23502", ""},
		{"name taken", `INSERT INTO people (name, initial, color, role) VALUES ('Ada', 'A', '#000001', 'parent')`, nil, store.ErrPersonNameTaken, "", ""},
		{"unique", `INSERT INTO people (name, initial, color, role, sso_subject) VALUES ('Bea', 'B', '#000003', 'parent', 'sub-1'), ('Cy', 'C', '#000004', 'parent', 'sub-1')`, nil, store.ErrConflict, "", ""},
		{"screen name taken", `INSERT INTO devices (name, kind, token_hash) VALUES ('Hall', 'wall', 'h1'), ('Hall', 'wall', 'h2')`, nil, store.ErrDeviceNameTaken, "", ""},
		{"color taken", `INSERT INTO people (name, initial, color, role) VALUES ('Zed', 'Z', $1, 'parent')`, []any{colorOf("Ada")}, store.ErrColorTaken, "", ""},
		{"data exception", `SELECT 1/0`, nil, nil, "SQLSTATE 22012", "division by zero"},
		{"invalid input quotes no value", `SELECT $1::text::int`, []any{"hunter2-secret"}, nil, "SQLSTATE 22P02", "hunter2-secret"},
		{"bad cast", `INSERT INTO people (name, initial, color, role, sort_order) VALUES ('Q', 'Q', '#000002', 'parent', 99999999999)`, nil, nil, "SQLSTATE 22003", "out of range"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := store.Exec(ctx, db, tc.name, tc.sql, tc.args...)
			if err == nil {
				t.Fatal("want an error")
			}
			if tc.is != nil && !errors.Is(err, tc.is) {
				t.Fatalf("got %v, want %v", err, tc.is)
			}
			if tc.is == nil && !strings.Contains(err.Error(), "SQLSTATE") {
				t.Fatalf("got %v, want an opaque SQLSTATE error", err)
			}
			if tc.is == nil {
				// The log line has the detail; the client's body does not.
				var buf strings.Builder
				got := kit.Fail(ctx, slog.New(slog.NewTextHandler(&buf, nil)), err)
				if !strings.Contains(buf.String(), "SQLSTATE") || !strings.Contains(buf.String(), tc.detail) {
					t.Fatalf("log %q lacks %q", buf.String(), tc.detail)
				}
				if tc.absent != "" && strings.Contains(buf.String(), tc.absent) {
					t.Fatalf("log %q holds %q", buf.String(), tc.absent)
				}
				if !strings.Contains(got.Error(), "internal error") || strings.Contains(got.Error(), tc.detail) || strings.Contains(got.Error(), "SQLSTATE") {
					t.Fatalf("body %q is not just 'internal error'", got.Error())
				}
			}
			// Whatever is wrapped, it is the store's own wrapper and the
			// plain error at the bottom: not a driver type.
			for e := err; e != nil; e = errors.Unwrap(e) {
				if tp := fmt.Sprintf("%T", e); strings.Contains(tp, "pgconn") || strings.Contains(tp, "pgx") {
					t.Fatalf("driver type %s escaped: %v", tp, err)
				}
			}
		})
	}
}
