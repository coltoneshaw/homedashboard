package auth_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// answer is what a PIN tapped on a pad comes to.
type answer int

const (
	// signedIn is a right PIN that opened the session (or, for the pad, the
	// write). It is not a guess, so it is no miss.
	signedIn answer = iota
	// wrongPIN is a *PinError with 4 tries left: a wrong PIN that was oneMiss.
	wrongPIN
	// personGone is store.ErrNotFound: the named person is not there or not
	// active, and the PIN was never looked at, so nothing is oneMiss.
	personGone
	// deviceGone is auth.ErrScreenGone: the screen was removed, and a right
	// PIN opened nothing.
	deviceGone
)

// what is one expected answer and how many misses the device holds after.
type what struct {
	answer answer
	misses int
}

var (
	// oneMiss is a wrong PIN, oneMiss once.
	oneMiss = what{wrongPIN, 1}
	// nobodyNamed is a named person who is gone, asked before any PIN is read.
	nobodyNamed = what{personGone, 0}
	// screenGone is a right PIN on a screen that was removed after the
	// request began: no session row, no miss.
	screenGone = what{deviceGone, 0}
)

// What a PIN answers when the screen or the person changes around it: when
// the pad is already showing it ("already"), after the named person is read
// and before the hash ("before the hash"), and after the hash ("after the
// hash"). Each state a parent can cause has its own answer for sign-in by
// PIN, for sign-in as one named person and for a parent's PIN on a write
// (the pad), and the device's count of wrong PINs after it, read through the
// store. A guess is never free: a PIN that was looked at and not accepted
// is one miss.
func TestAPINTappedWhileTheWorldChangesGetsItsOwnAnswer(t *testing.T) {
	t.Parallel()
	removed := func(t *testing.T, f *fixture) {
		t.Helper()
		if _, err := f.db.DeviceRevoke(t.Context(), f.device.ID); err != nil {
			t.Fatal(err)
		}
	}
	deleted := func(t *testing.T, f *fixture) {
		t.Helper()
		// true: the fixture has proxy sign-in on, so Rowan is still a way in.
		if err := f.db.PersonDelete(t.Context(), f.alex.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	reset := func(t *testing.T, f *fixture) {
		t.Helper()
		if err := f.svc.SetPIN(t.Context(), f.alex.ID, "8642"); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name   string
		change func(t *testing.T, f *fixture)
		// when is "already", "before the hash" or "after the hash".
		when string
		// pin is Alex's right PIN (1234) or a wrong one (0000).
		pin string
		// signIn, named and pad are the answers of StartPIN, StartPINFor
		// and ActAsParent.
		signIn, named, pad what
	}{
		// The screen is removed. Every way in re-checks the screen with its
		// row held, so a right PIN opens no session row and says
		// ErrScreenGone (the routes answer it 401).
		{"the screen is removed", removed, "already", "1234", screenGone, screenGone, screenGone},
		{"the screen is removed", removed, "before the hash", "1234", screenGone, screenGone, screenGone},
		{"the screen is removed", removed, "after the hash", "1234", screenGone, screenGone, screenGone},
		{"the screen is removed", removed, "already", "0000", oneMiss, oneMiss, oneMiss},
		{"the screen is removed", removed, "after the hash", "0000", oneMiss, oneMiss, oneMiss},
		// The person is deleted or made inactive: a wrong PIN, oneMiss, as if
		// nobody had that PIN; a named person who is already gone is refused
		// before the PIN is read.
		{"the person is deleted", deleted, "already", "1234", oneMiss, nobodyNamed, oneMiss},
		{"the person is deleted", deleted, "before the hash", "1234", oneMiss, oneMiss, oneMiss},
		{"the person is deleted", deleted, "after the hash", "1234", oneMiss, oneMiss, oneMiss},
		{"the person is deleted", deleted, "already", "0000", oneMiss, nobodyNamed, oneMiss},
		{"the person is deleted", deleted, "after the hash", "0000", oneMiss, oneMiss, oneMiss},
		{"the person is made inactive", deactivateAlex, "already", "1234", oneMiss, nobodyNamed, oneMiss},
		{"the person is made inactive", deactivateAlex, "before the hash", "1234", oneMiss, oneMiss, oneMiss},
		{"the person is made inactive", deactivateAlex, "after the hash", "1234", oneMiss, oneMiss, oneMiss},
		{"the person is made inactive", deactivateAlex, "already", "0000", oneMiss, nobodyNamed, oneMiss},
		{"the person is made inactive", deactivateAlex, "after the hash", "0000", oneMiss, oneMiss, oneMiss},
		// The PIN is reset: the old one is wrong now, oneMiss, in every case.
		{"the PIN is reset", reset, "already", "1234", oneMiss, oneMiss, oneMiss},
		{"the PIN is reset", reset, "before the hash", "1234", oneMiss, oneMiss, oneMiss},
		{"the PIN is reset", reset, "after the hash", "1234", oneMiss, oneMiss, oneMiss},
		{"the PIN is reset", reset, "already", "0000", oneMiss, oneMiss, oneMiss},
		{"the PIN is reset", reset, "after the hash", "0000", oneMiss, oneMiss, oneMiss},
	} {
		for _, how := range []struct {
			name string
			want func(signIn, named, pad what) what
		}{
			{"signs in", func(s, _, _ what) what { return s }},
			{"signs in as them", func(_, n, _ what) what { return n }},
			{"a parent's PIN on a write", func(_, _, p what) what { return p }},
		} {
			want := how.want(tc.signIn, tc.named, tc.pad)
			t.Run(tc.name+", "+tc.when+", PIN "+tc.pin+", "+how.name, func(t *testing.T) {
				t.Parallel()
				f := newFixture(t, start)
				ctx := t.Context()
				// The pad's identity is read before anything changes: it is
				// the screen as the request found it.
				id := f.resolve(t, auth.Request{DeviceToken: f.deviceToken})
				once := sync.Once{}
				run := func(int64) { once.Do(func() { tc.change(t, f) }) }
				switch tc.when {
				case "already":
					tc.change(t, f)
				case "before the hash":
					auth.SetBeforeHash(f.svc, run)
				default:
					auth.SetAfterHash(f.svc, run)
				}
				var err error
				switch how.name {
				case "signs in":
					_, _, err = f.svc.StartPIN(ctx, f.device.ID, tc.pin, false)
				case "signs in as them":
					_, _, err = f.svc.StartPINFor(ctx, f.device.ID, f.alex.ID, tc.pin)
				default:
					_, _, err = f.svc.ActAsParent(ctx, id, tc.pin)
				}
				auth.SetBeforeHash(f.svc, nil)
				auth.SetAfterHash(f.svc, nil)

				switch want.answer {
				case signedIn:
					if err != nil {
						t.Fatalf("a right PIN was refused: %v", err)
					}
				case wrongPIN:
					pe, isPin := errors.AsType[*auth.PinError](err)
					if !isPin || pe.Locked || pe.TriesLeft != 4 || pe.Message() != "Wrong PIN. 4 tries left." {
						t.Fatalf("want a oneMiss wrong PIN with 4 tries left, got %v", err)
					}
				case deviceGone:
					if !errors.Is(err, auth.ErrScreenGone) {
						t.Fatalf("want auth.ErrScreenGone, got %v", err)
					}
				case personGone:
					if !errors.Is(err, store.ErrNotFound) {
						t.Fatalf("want store.ErrNotFound, got %v", err)
					}
					if _, isPin := errors.AsType[*auth.PinError](err); isPin {
						t.Fatalf("a refusal that says the PIN was wrong: %v", err)
					}
				}
				if got := missCount(t, f.db, f.clk.Now()); got != want.misses {
					t.Fatalf("the device holds %d misses, want %d", got, want.misses)
				}
			})
		}
	}
}

// missCount is how many wrong PINs the store holds, on every device, in the
// last two days.
func missCount(t *testing.T, db *store.DB, now time.Time) int {
	t.Helper()
	misses, _, err := db.PinMissesSince(t.Context(), now.Add(-48*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return len(misses)
}
