package store_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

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
		name string
		sql  string
		args []any
		is   error // nil: opaque
	}{
		{"check", `INSERT INTO people (name, initial, color, role) VALUES ('X', 'X', $1, 'parent')`, []any{"red"}, store.ErrInvalid},
		{"not null", `INSERT INTO people (name, initial, color, role) VALUES ('Y', 'Y', NULL, 'parent')`, nil, store.ErrInvalid},
		{"unique", `INSERT INTO people (name, initial, color, role) VALUES ('Ada', 'A', '#000001', 'parent')`, nil, store.ErrConflict},
		{"color taken", `INSERT INTO people (name, initial, color, role) VALUES ('Zed', 'Z', $1, 'parent')`, []any{colourOf("Ada")}, store.ErrColorTaken},
		{"bad text", `SELECT 1/0`, nil, nil},
		{"bad cast", `INSERT INTO people (name, initial, color, role, sort_order) VALUES ('Q', 'Q', '#000002', 'parent', 99999999999)`, nil, nil},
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
