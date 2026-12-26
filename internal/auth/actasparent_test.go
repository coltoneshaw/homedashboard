package auth_test

import (
	"errors"
	"net/netip"
	"strings"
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
	const rounds, each = 60, 3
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

// Away mode going on and off while the pad is used, the screen is locked and
// unlocked, and the PIN of whoever turns it changes: the lock order at the top
// of pinsession.go holds for all of them, so none is ever the one a deadlock
// aborts. A wrong or locked answer from the pad is fine; any other error is
// not.
func TestAwayRacingSignInsMakesNoError(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	parent := f.alex.ID
	const rounds = 40
	for round := range rounds {
		if _, err := f.db.DeviceSetLocked(ctx, f.device.ID, false); err != nil {
			t.Fatal(err)
		}
		id := f.resolve(t, auth.Request{DeviceToken: f.deviceToken})
		away := func(on bool) func() error {
			return func() error {
				_, err := f.db.AwaySet(ctx, store.AwayParams{Away: on, ByID: parent, DeviceID: f.device.ID})
				return err
			}
		}
		pad := func() error {
			// The PIN is hashed anew beside this, so a right one may be wrong
			// by the time it is recorded.
			_, _, err := f.svc.ActAsParent(ctx, id, "1234")
			if _, refused := errors.AsType[*auth.PinError](err); refused {
				return nil
			}
			return err
		}
		work := []func() error{
			away(true), away(false), away(true),
			pad, pad,
			func() error { _, err := f.db.DeviceSetLocked(ctx, f.device.ID, true); return err },
			func() error { return f.svc.SetPIN(ctx, parent, "1234") },
		}
		var wg sync.WaitGroup
		errs := make([]error, len(work))
		for i, do := range work {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errs[i] = do()
			}()
		}
		wg.Wait()
		if err := errors.Join(errs...); err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
	}
}

// A PIN change for a person racing PIN sign-ins and pad writes on a screen
// where that person has a session open. The change takes the throttle rows
// before it ends sessions, as a sign-in does, so neither side is ever the one
// a deadlock aborts. A wrong or locked answer is fine; any other error is
// not. After the change none of the person's sessions is open and the old PIN
// signs in nowhere.
func TestPinChangeRacingSignInsMakesNoError(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	const rounds, each = 60, 3
	pins := [2]string{"1234", "4321"}
	// A kid's sign-in on the screen ends the device's open sessions, which
	// include Alex's, while holding the throttle row: the side of the race
	// that the PIN change has to meet in the same order.
	if err := f.svc.SetPIN(ctx, f.fi.ID, "2468"); err != nil {
		t.Fatal(err)
	}
	for round := range rounds {
		old, next := pins[round%2], pins[(round+1)%2]
		// Wrong guesses of the last round may have locked the screen: then
		// there is no session to race, and the round still runs.
		if _, _, err := f.svc.StartPIN(ctx, f.device.ID, old, false); pinOnly(err) != nil {
			t.Fatalf("round %d: open the session: %v", round, err)
		}
		id := f.resolve(t, auth.Request{DeviceToken: f.deviceToken})
		var (
			wg     sync.WaitGroup
			mu     sync.Mutex
			tokens []string
			errs   = make([]error, 3*each+1)
		)
		keep := func(token string) {
			mu.Lock()
			defer mu.Unlock()
			tokens = append(tokens, token)
		}
		for i := range each {
			wg.Add(2)
			go func() {
				defer wg.Done()
				token, _, err := f.svc.StartPIN(ctx, f.device.ID, old, false)
				keep(token)
				errs[2*i] = pinOnly(err)
				// The kid's PIN is right and stays so.
				_, _, err = f.svc.StartPIN(ctx, f.device.ID, "2468", false)
				errs[2*each+1+i] = pinOnly(err)
			}()
			go func() {
				defer wg.Done()
				_, token, err := f.svc.ActAsParent(ctx, id, old)
				keep(token)
				errs[2*i+1] = pinOnly(err)
			}()
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[2*each] = f.svc.SetPIN(ctx, f.alex.ID, next)
		}()
		wg.Wait()
		if err := errors.Join(errs...); err != nil {
			t.Fatalf("round %d: a sign-in or the PIN change failed: %v", round, err)
		}
		for _, token := range tokens {
			if token == "" {
				continue
			}
			if got := f.resolve(t, auth.Request{DeviceToken: f.deviceToken, PinToken: token}); got.Principal.Kind == auth.KindPIN {
				t.Fatalf("round %d: a session of the person is still open after the change", round)
			}
		}
		if _, _, err := f.svc.StartPIN(ctx, f.device.ID, old, false); err == nil {
			t.Fatalf("round %d: the old PIN still signs in", round)
		}
	}
}

// pinOnly is err unless it is a wrong or locked PIN, which a racing sign-in
// may fairly get once the PIN has changed.
func pinOnly(err error) error {
	if _, ok := errors.AsType[*auth.PinError](err); ok {
		return nil
	}
	return err
}

// A kid's sign-in holds the throttle row and then ends the screen's open
// sessions, Alex's among them. Alex's PIN changes over and over while kids
// sign in and Alex's session is opened again, so the two overlap often: no
// side gets an error.
func TestPinChangeRacingAKidSignInMakesNoError(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	if err := f.svc.SetPIN(ctx, f.fi.ID, "2468"); err != nil {
		t.Fatal(err)
	}
	const changes, kids = 150, 3
	var (
		wg   sync.WaitGroup
		done = make(chan struct{})
		errs = make([]error, kids+2)
	)
	for i := range kids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				default:
				}
				_, _, err := f.svc.StartPIN(ctx, f.device.ID, "2468", false)
				if err = pinOnly(err); err != nil {
					errs[i] = err
					return
				}
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done:
				return
			default:
			}
			if _, _, err := f.svc.OpenPinSession(ctx, f.device.ID, f.alex.ID); err != nil {
				errs[kids] = err
				return
			}
		}
	}()
	pins := [2]string{"1234", "4321"}
	for round := range changes {
		if err := f.svc.SetPIN(ctx, f.alex.ID, pins[(round+1)%2]); err != nil {
			errs[kids+1] = err
			break
		}
	}
	close(done)
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Fatalf("a sign-in or the PIN change failed: %v", err)
	}
}

// A setup that finishes between a second redeem's gate and its read of the
// mode, or its check of the PIN, answers like every late redeem
// (ErrSetupNotFound) whatever PIN it typed: never "wrong PIN" and never "that
// PIN is taken", so the order of the answers tells nothing about a PIN.
func TestSetupRedeemBeatenToTheDeviceIsNotFound(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// existing leaves Alex with a PIN and no live screen, so the redeem
		// is in the existing-parent mode; otherwise nobody has a PIN.
		existing bool
		pin      string
		// late makes the screen and the PIN appear after the new-parent path
		// looked for a screen and before it looked at the PIN.
		late bool
	}{
		{"existing parent, a wrong PIN", true, "9999", false},
		{"existing parent, the parent's right PIN", true, "1234", false},
		{"new parent, a PIN nobody has", false, "9999", false},
		{"new parent, the PIN the other setup just made", false, "7777", false},
		{"new parent, a screen and the PIN appear after the screen check", false, "7777", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, start)
			ctx := t.Context()
			if _, err := f.db.DeviceRevoke(ctx, f.device.ID); err != nil {
				t.Fatal(err)
			}
			if !tc.existing {
				if err := f.svc.ClearPIN(ctx, f.alex.ID); err != nil {
					t.Fatal(err)
				}
			}
			var out strings.Builder
			if err := f.svc.SetupTick(ctx, &out); err != nil {
				t.Fatal(err)
			}
			_, after, ok := strings.Cut(out.String(), "Setup code: ")
			code, _, found := strings.Cut(after, ".")
			if !ok || !found {
				t.Fatalf("no code printed: %q", out.String())
			}
			// Another browser finishes just after this one's gate: a screen
			// appears, and in the new-parent mode a parent with the PIN 7777.
			beat := func() {
				if !tc.existing {
					if err := f.svc.SetPIN(ctx, f.alex.ID, "7777"); err != nil {
						t.Error(err)
					}
				}
				if _, _, err := f.svc.DeviceAdd(ctx, store.DeviceParams{Name: "Other wall", Kind: "wall"}); err != nil {
					t.Error(err)
				}
			}
			if tc.late {
				auth.SetAfterScreenCheck(f.svc, beat)
			} else {
				auth.SetBeforeHash(f.svc, func(int64) { beat() })
			}
			_, err := f.svc.SetupFinish(ctx, netip.MustParseAddr("203.0.113.5"), auth.SetupInput{
				Code: code, Name: "Jo", PIN: tc.pin, DeviceName: "Kitchen", DeviceKind: "wall",
			})
			if !errors.Is(err, auth.ErrSetupNotFound) {
				t.Fatalf("got %v, want ErrSetupNotFound", err)
			}
		})
	}
}

// Two clears at once, or a clear beside a set, meet at the PIN lock and never
// on the throttle rows and sessions in opposite orders: none fails.
func TestClearsAndSetsRacingMakeNoError(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	if err := f.svc.SetPIN(ctx, f.fi.ID, "2468"); err != nil {
		t.Fatal(err)
	}
	const rounds = 30
	for round := range rounds {
		var (
			wg   sync.WaitGroup
			errs = make([]error, 5)
		)
		run := func(i int, fn func() error) {
			wg.Go(func() { errs[i] = fn() })
		}
		run(0, func() error { return f.svc.ClearPIN(ctx, f.fi.ID) })
		run(1, func() error { return f.svc.ClearPIN(ctx, f.fi.ID) })
		run(2, func() error { return f.svc.ClearPIN(ctx, f.alex.ID) })
		run(3, func() error { return f.svc.SetPIN(ctx, f.fi.ID, "2468") })
		run(4, func() error { return f.svc.SetPIN(ctx, f.alex.ID, "1234") })
		wg.Wait()
		if err := errors.Join(errs...); err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
		if err := f.svc.SetPIN(ctx, f.fi.ID, "2468"); err != nil {
			t.Fatal(err)
		}
		if err := f.svc.SetPIN(ctx, f.alex.ID, "1234"); err != nil {
			t.Fatal(err)
		}
	}
}
