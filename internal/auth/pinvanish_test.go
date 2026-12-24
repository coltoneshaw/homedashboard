package auth_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// What a PIN answers when the screen or the person changes under it, between
// the PIN being read and it being checked: each is a refusal the route can
// map, never an error that reaches the client as a 500.
func TestAPINTappedWhileTheWorldChangesIsARefusal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		change func(t *testing.T, f *fixture)
	}{
		{"the screen is removed", func(t *testing.T, f *fixture) {
			t.Helper()
			if err := f.db.DeviceRevoke(t.Context(), f.device.ID); err != nil {
				t.Fatal(err)
			}
		}},
		{"the person is deleted", func(t *testing.T, f *fixture) {
			t.Helper()
			if err := f.db.PersonDelete(t.Context(), f.alex.ID); err != nil {
				t.Fatal(err)
			}
		}},
		{"the person is made inactive", deactivateAlex},
		{"the PIN is reset", func(t *testing.T, f *fixture) {
			t.Helper()
			if err := f.svc.SetPIN(t.Context(), f.alex.ID, "8642"); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		for _, hook := range []string{"before the hash", "after the hash"} {
			for _, how := range []string{"signs in", "signs in as them"} {
				t.Run(tc.name+", "+hook+", "+how, func(t *testing.T) {
					t.Parallel()
					f := newFixture(t, start)
					once := sync.Once{}
					run := func(int64) { once.Do(func() { tc.change(t, f) }) }
					if hook == "before the hash" {
						auth.SetBeforeHash(f.svc, run)
					} else {
						auth.SetAfterHash(f.svc, run)
					}
					var err error
					if how == "signs in" {
						_, _, err = f.svc.StartPIN(t.Context(), f.device.ID, "1234", false)
					} else {
						_, _, err = f.svc.StartPINFor(t.Context(), f.device.ID, f.alex.ID, "1234")
					}
					auth.SetBeforeHash(f.svc, nil)
					auth.SetAfterHash(f.svc, nil)
					if err == nil {
						return
					}
					if _, ok := errors.AsType[*auth.PinError](err); ok || errors.Is(err, store.ErrNotFound) ||
						errors.Is(err, auth.ErrNoPIN) || errors.Is(err, store.ErrConflict) {
						return
					}
					t.Fatalf("a refusal was expected, got %v", err)
				})
			}
		}
	}
}
