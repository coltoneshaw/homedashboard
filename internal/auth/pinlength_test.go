package auth_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
)

func TestTypedPIN(t *testing.T) {
	t.Parallel()
	for pin, want := range map[string]bool{
		"1": true, "123": true, "1234": true, "123456789": true, strings.Repeat("1", 64): true,
		"": false, strings.Repeat("1", 65): false, "12a4": false, " 1234": false, "１２３４": false,
	} {
		if auth.TypedPIN(pin) != want {
			t.Errorf("TypedPIN(%q) = %v", pin, !want)
		}
	}
}

// TestAWrongPINOfAnyLengthIsOneGuess holds that a guess says nothing of how
// long a PIN is: each length, those no PIN can have included, is hashed,
// counted and answered as the others are, by every way to type one.
func TestAWrongPINOfAnyLengthIsOneGuess(t *testing.T) {
	t.Parallel()
	ways := map[string]func(t *testing.T, f *fixture, pin string) error{
		"sign-in": func(t *testing.T, f *fixture, pin string) error {
			t.Helper()
			_, _, err := f.svc.StartPIN(t.Context(), f.device.ID, pin, false)
			return err
		},
		"sign-in as one person": func(t *testing.T, f *fixture, pin string) error {
			t.Helper()
			_, _, err := f.svc.StartPINFor(t.Context(), f.device.ID, f.alex.ID, pin)
			return err
		},
		"a parent's PIN on a write": func(t *testing.T, f *fixture, pin string) error {
			t.Helper()
			id := f.resolve(t, auth.Request{DeviceToken: f.deviceToken})
			_, _, err := f.svc.ActAsParent(t.Context(), id, pin)
			return err
		},
	}
	for way, guess := range ways {
		for _, pin := range []string{"9", "999", "9999", "999999", "99999999", "999999999", strings.Repeat("9", 64)} {
			t.Run(way+"/"+pin, func(t *testing.T) {
				t.Parallel()
				f := newFixture(t, start)
				hashes := 0
				auth.SetBeforeHash(f.svc, func(int64) { hashes++ })

				err := guess(t, f, pin)
				pe, ok := errors.AsType[*auth.PinError](err)
				if !ok || pe.Locked || pe.Message() != "Wrong PIN. 4 tries left." {
					t.Fatalf("answer: %v", err)
				}
				if n := missCount(t, f.db, f.clk.Now()); n != 1 {
					t.Errorf("counted %d times, want 1", n)
				}
				if hashes != 1 {
					t.Errorf("hashed %d times, want 1", hashes)
				}
			})
		}
	}
}
