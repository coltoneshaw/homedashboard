package auth_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// A parent's PIN on the pad with a write: the same steps as sign-in with
// parentOnly. At a bare unlocked screen it signs the parent in there; with a
// kid or another parent signed in, or on a locked screen, it covers that
// one write and the screen is who it was.
func TestActAsParent(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// signedIn puts that person's session on the device first: "fi" or
		// "jo", another parent.
		signedIn string
		locked   bool
		noDevice bool
		pin      string
		// signsIn says the parent is signed in on the screen afterwards.
		signsIn     bool
		want        error
		wantMessage string
	}{
		{name: "the bare wall, a parent's PIN", pin: "1234", signsIn: true},
		{name: "a kid signed in, a parent's PIN", signedIn: "fi", pin: "1234"},
		{name: "another parent signed in, a parent's PIN", signedIn: "jo", pin: "1234"},
		{name: "a locked bare wall, a parent's PIN", locked: true, pin: "1234"},
		{name: "a wrong PIN", pin: "0000", wantMessage: "Wrong PIN. 4 tries left."},
		{name: "a wrong PIN with a kid signed in", signedIn: "fi", pin: "0000", wantMessage: "Wrong PIN. 4 tries left."},
		{name: "a kid's PIN", pin: "2468", want: auth.ErrNotParent},
		{name: "no device", noDevice: true, pin: "1234", want: auth.ErrNoDevice},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, start)
			ctx := t.Context()
			if err := f.svc.SetPIN(ctx, f.fi.ID, "2468"); err != nil {
				t.Fatal(err)
			}
			jo, err := f.db.PersonCreate(ctx, store.PersonParams{
				Name: "Jo", Initial: "J", Color: "#ffd166", Role: auth.RoleParent, SortOrder: 3, Active: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			if tc.locked {
				if _, err := f.db.DeviceSetLocked(ctx, f.device.ID, true); err != nil {
					t.Fatal(err)
				}
			}
			req := auth.Request{DeviceToken: f.deviceToken}
			var before int64
			if tc.signedIn != "" {
				before = map[string]int64{"fi": f.fi.ID, "jo": jo.ID}[tc.signedIn]
				token, _, err := f.svc.OpenPinSession(ctx, f.device.ID, before)
				if err != nil {
					t.Fatal(err)
				}
				req.PinToken = token
			}
			id := f.resolve(t, req)
			if tc.noDevice {
				id = auth.Identity{Principal: auth.Principal{Kind: auth.KindSSO, PersonID: f.fi.ID, Role: auth.RoleKid}}
			}

			got, token, err := f.svc.ActAsParent(ctx, id, tc.pin)
			switch {
			case tc.want != nil:
				if !errors.Is(err, tc.want) || token != "" {
					t.Fatalf("err %v and a token %v, want %v", err, token != "", tc.want)
				}
			case tc.wantMessage != "":
				pinErr, ok := errors.AsType[*auth.PinError](err)
				if !ok || pinErr.Message() != tc.wantMessage || token != "" {
					t.Fatalf("err %v, want %q", err, tc.wantMessage)
				}
			default:
				if err != nil {
					t.Fatal(err)
				}
				want := auth.Principal{Kind: auth.KindPIN, DeviceID: f.device.ID, PersonID: f.alex.ID, Role: auth.RoleParent}
				if got.Principal != want || got.Device == nil || got.Device.ID != f.device.ID {
					t.Fatalf("got %+v", got.Principal)
				}
				if (token != "") != tc.signsIn || (got.PinSession != nil) != tc.signsIn {
					t.Fatalf("token %v and session %v, want a sign-in %v", token != "", got.PinSession != nil, tc.signsIn)
				}
			}

			// The screen as the next request finds it, with the cookies it
			// would carry: the new session's when the pad signed in.
			next := req
			if token != "" {
				next.PinToken = token
			}
			after := f.resolve(t, next).Principal
			switch {
			case tc.signsIn && (after.Kind != auth.KindPIN || after.PersonID != f.alex.ID):
				t.Errorf("Alex is not signed in after the pad: %+v", after)
			case !tc.signsIn && before != 0 && (after.Kind != auth.KindPIN || after.PersonID != before):
				t.Errorf("person %d is no longer signed in: %+v", before, after)
			case !tc.signsIn && before == 0 && after.Kind != auth.KindDevice:
				t.Errorf("the bare wall is now %+v", after)
			}
		})
	}
}

// A parent's session lasts ParentPinMaxAge at most and a kid's PinMaxAge;
// both end after the same idle time.
func TestPinSessionLastsByRole(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		parent bool
		want   time.Duration
	}{
		{"a parent", true, auth.ParentPinMaxAge},
		{"a kid", false, 30 * time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, start)
			if err := f.svc.SetPIN(t.Context(), f.fi.ID, "2468"); err != nil {
				t.Fatal(err)
			}
			pin := map[bool]string{true: "1234", false: "2468"}[tc.parent]
			_, sess, err := f.svc.StartPIN(t.Context(), f.device.ID, pin, false)
			if err != nil {
				t.Fatal(err)
			}
			if got := sess.ExpiresAt.Sub(sess.CreatedAt); got != tc.want {
				t.Fatalf("lasts %v, want %v", got, tc.want)
			}
		})
	}
}

// Wrong PINs for one request and at sign-in are one count on the device,
// and the lock refuses both.
func TestActAsParentSharesTheThrottle(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	wall := f.resolve(t, auth.Request{DeviceToken: f.deviceToken})
	for range 3 {
		if _, _, err := f.svc.ActAsParent(ctx, wall, "0000"); err == nil {
			t.Fatal("a wrong PIN was taken")
		}
	}
	if e := f.wrong(t); e.Message() != "Wrong PIN. 1 try left." {
		t.Fatalf("at sign-in after three for a request: %q", e.Message())
	}
	_, _, err := f.svc.ActAsParent(ctx, wall, "0000")
	if pinErr, ok := errors.AsType[*auth.PinError](err); !ok || !pinErr.Locked || pinErr.Refused {
		t.Fatalf("the fifth: %v", err)
	}
	for name, try := range map[string]func() error{
		"for a request": func() error { _, _, err := f.svc.ActAsParent(ctx, wall, "1234"); return err },
		"at sign-in":    func() error { _, _, err := f.svc.StartPIN(ctx, f.device.ID, "1234", true); return err },
	} {
		if pinErr, ok := errors.AsType[*auth.PinError](try()); !ok || !pinErr.Refused {
			t.Errorf("the right PIN %s while locked: %v", name, try())
		}
	}
}

// A pad sign-in racing kid lock turned on: whichever lands first, a locked
// screen never ends up holding a live PIN session. The sign-in decides under
// the lock DeviceSetLocked takes, not from the device row read before it.
func TestPadSignInRacingTheLockLeavesNoSessionOnALockedScreen(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	const rounds = 40
	signedIn := 0
	for range rounds {
		if _, err := f.db.DeviceSetLocked(ctx, f.device.ID, false); err != nil {
			t.Fatal(err)
		}
		// The identity is read while the screen is bare and unlocked, as
		// the request that races the lock read it.
		id := f.resolve(t, auth.Request{DeviceToken: f.deviceToken})
		if id.Principal.Kind != auth.KindDevice || id.Device.LockedAt != nil {
			t.Fatalf("the round does not start bare: %+v", id.Principal)
		}
		var (
			wg      sync.WaitGroup
			actErr  error
			lockErr error
			token   string
		)
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, token, actErr = f.svc.ActAsParent(ctx, id, "1234")
		}()
		go func() {
			defer wg.Done()
			_, lockErr = f.db.DeviceSetLocked(ctx, f.device.ID, true)
		}()
		wg.Wait()
		if actErr != nil || lockErr != nil {
			t.Fatalf("pad sign-in: %v, lock: %v", actErr, lockErr)
		}
		if token != "" {
			signedIn++
		}
		dev, err := f.db.DeviceGet(ctx, f.device.ID)
		if err != nil {
			t.Fatal(err)
		}
		if dev.LockedAt == nil {
			t.Fatal("the screen is not locked after the lock")
		}
		got := f.resolve(t, auth.Request{DeviceToken: f.deviceToken, PinToken: token})
		if got.Principal.Kind == auth.KindPIN {
			t.Fatalf("a locked screen holds a live PIN session after round %d", signedIn)
		}
	}
	t.Logf("the pad signed in first in %d of %d rounds", signedIn, rounds)
}

// An unlock and a right-PIN pad write on one screen take the same locks in
// the same order, so neither is ever the one a deadlock aborts.
func TestUnlockRacingThePadMakesNoError(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	const rounds, each = 100, 4
	for round := range rounds {
		// A bare, unlocked screen: locking it ends any session on it.
		for _, locked := range []bool{true, false} {
			if _, err := f.db.DeviceSetLocked(ctx, f.device.ID, locked); err != nil {
				t.Fatal(err)
			}
		}
		id := f.resolve(t, auth.Request{DeviceToken: f.deviceToken})
		// Several of each at once, so the two sets of locks overlap often.
		var (
			wg   sync.WaitGroup
			errs = make([]error, 2*each)
		)
		for i := range each {
			wg.Add(2)
			go func() {
				defer wg.Done()
				_, _, errs[2*i] = f.svc.ActAsParent(ctx, id, "1234")
			}()
			go func() {
				defer wg.Done()
				_, errs[2*i+1] = f.svc.UnlockPIN(ctx, f.device.ID)
			}()
		}
		wg.Wait()
		if err := errors.Join(errs...); err != nil {
			t.Fatalf("round %d: a pad write or an unlock failed: %v", round, err)
		}
	}
}
