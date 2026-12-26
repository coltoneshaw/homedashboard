package auth_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The household's zone in the scratch database is America/Chicago, so start
// (16:05 UTC) is 10:05 AM there.

// guess is one PIN tapped on the fixture's wall, the way a request would.
type guess struct {
	pin string
	// how: "sign-in", "parent-only", "for-kid" (StartPINFor naming Fi) or
	// "header" (ActAsParent, the X-Parent-Pin path).
	how string
}

func (f *fixture) try(t *testing.T, g guess) error {
	t.Helper()
	ctx := t.Context()
	switch g.how {
	case "parent-only":
		_, _, err := f.svc.StartPIN(ctx, f.device.ID, g.pin, true)
		return err
	case "for-kid":
		_, _, err := f.svc.StartPINFor(ctx, f.device.ID, f.fi.ID, g.pin)
		return err
	case "header":
		_, _, err := f.svc.ActAsParent(ctx, f.resolve(t, auth.Request{DeviceToken: f.deviceToken}), g.pin)
		return err
	default:
		_, _, err := f.svc.StartPIN(ctx, f.device.ID, g.pin, false)
		return err
	}
}

// counted is true for a wrong PIN that was looked at and counted.
func counted(err error) bool {
	pinErr, ok := errors.AsType[*auth.PinError](err)
	return ok && !pinErr.Refused
}

// maxInWindow is the most of times (in order) that fall inside any span w.
func maxInWindow(times []time.Time, w time.Duration) int {
	most := 0
	for i := range times {
		n := 0
		for j := i; j < len(times) && times[j].Sub(times[i]) < w; j++ {
			n++
		}
		most = max(most, n)
	}
	return most
}

// The attack: a kid who knows their own PIN guesses at a parent's, four at a
// time, signing in as themselves between. Whatever path the guesses and the
// kid's own PIN take, no 15 minutes count more than 5 wrong PINs and no day
// more than 20, across 200 rounds.
func TestAKidsOwnPINBuysNoGuesses(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		wrongVia string
		rightVia string
	}{
		{"sign-in, then sign in as themselves", "sign-in", "sign-in"},
		{"the header, then sign in as themselves", "header", "sign-in"},
		{"parent-only sign-in, then sign in as themselves", "parent-only", "sign-in"},
		{"the header, then their own PIN in the header", "header", "header"},
		{"sign-in, then their own PIN where a parent is needed", "sign-in", "parent-only"},
		{"naming themselves with a wrong PIN, then their own", "for-kid", "for-kid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, start)
			if err := f.svc.SetPIN(t.Context(), f.fi.ID, "2468"); err != nil {
				t.Fatal(err)
			}
			var misses []time.Time
			refused := 0
			for round := range 200 {
				for range 4 {
					err := f.try(t, guess{pin: "0000", how: tc.wrongVia})
					if counted(err) {
						misses = append(misses, f.clk.Now())
					} else if pinErr, ok := errors.AsType[*auth.PinError](err); ok && pinErr.Refused {
						refused++
					} else {
						t.Fatalf("round %d: a wrong PIN gave %v", round, err)
					}
					f.clk.Advance(30 * time.Second)
				}
				err := f.try(t, guess{pin: "2468", how: tc.rightVia})
				if counted(err) {
					t.Fatalf("round %d: the kid's own PIN was counted as wrong: %v", round, err)
				}
				f.clk.Advance(30 * time.Second)
			}
			if most := maxInWindow(misses, auth.PinShortWindow); most > auth.PinShortTries {
				t.Errorf("%d wrong PINs counted in 15 minutes, the cap is %d", most, auth.PinShortTries)
			}
			if most := maxInWindow(misses, auth.PinDayWindow); most > auth.PinDayTries {
				t.Errorf("%d wrong PINs counted in a day, the cap is %d", most, auth.PinDayTries)
			}
			// 200 rounds over 500 minutes: the day's cap is what stops it.
			if len(misses) != auth.PinDayTries || refused == 0 {
				t.Errorf("%d wrong PINs counted and %d refused, want %d and the rest refused", len(misses), refused, auth.PinDayTries)
			}
		})
	}
}

// A wall with a family tapping PINs: typos and right PINs. None of these
// is ever locked.
func TestHonestTyposAreNeverLocked(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// Each step is a PIN and the minutes until the next.
		steps []struct {
			pin  string
			wait time.Duration
		}
	}{
		{"one typo, then right", steps("0000", 0, "2468", 0)},
		{"two typos, then right", steps("0000", 0, "0001", 0, "2468", 0)},
		{"four typos, then right", steps("0000", 0, "0001", 0, "0002", 0, "0003", 0, "2468", 0)},
		{
			"two typos twice in fifteen minutes",
			steps("0000", 0, "0001", 0, "2468", 5*time.Minute, "0000", 0, "0001", 0, "2468", 0),
		},
		{
			"four typos, a quarter hour off, four more",
			steps("0000", 0, "0001", 0, "0002", 0, "0003", 0, "2468", 15*time.Minute,
				"0000", 0, "0001", 0, "0002", 0, "0003", 0, "2468", 0),
		},
		{
			"a parent's four typos and right, then four more",
			steps("0000", 0, "0001", 0, "0002", 0, "0003", 0, "1234", 0, "0000", 0, "0001", 0, "0002", 0, "0003", 0, "1234", 0),
		},
		{
			// A busy day: 60 sign-ins, a typo every 20 taps (3 a day), well
			// under the 20.
			"a busy day",
			busyDay(),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, start)
			if err := f.svc.SetPIN(t.Context(), f.fi.ID, "2468"); err != nil {
				t.Fatal(err)
			}
			for i, s := range tc.steps {
				err := f.try(t, guess{pin: s.pin})
				if pinErr, ok := errors.AsType[*auth.PinError](err); ok && pinErr.Locked {
					t.Fatalf("step %d (%s): locked: %q", i, s.pin, pinErr.Message())
				}
				f.clk.Advance(s.wait)
			}
		})
	}
}

func steps(pairs ...any) []struct {
	pin  string
	wait time.Duration
} {
	var out []struct {
		pin  string
		wait time.Duration
	}
	for i := 0; i < len(pairs); i += 2 {
		var wait time.Duration
		switch w := pairs[i+1].(type) {
		case time.Duration:
			wait = w
		case int:
			wait = time.Duration(w)
		}
		out = append(out, struct {
			pin  string
			wait time.Duration
		}{pairs[i].(string), wait})
	}
	return out
}

// busyDay is 60 sign-ins 15 minutes apart, kids and a parent, with a typo
// before every seventh.
func busyDay() []struct {
	pin  string
	wait time.Duration
} {
	var pairs []any
	for i := range 60 {
		if i%7 == 0 {
			pairs = append(pairs, "9999", 0)
		}
		pin := "2468"
		if i%3 == 0 {
			pin = "1234"
		}
		pairs = append(pairs, pin, 15*time.Minute)
	}
	return steps(pairs...)
}

// Five wrong PINs in 15 minutes lock the wall until the first of them is 15
// minutes old, and the window slides: one more try opens as each ages out.
func TestTheShortWindowSlides(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	for range 4 {
		f.wrong(t)
		f.clk.Advance(time.Minute)
	}
	// 10:09: the fifth fills the window; the first (10:05) ages out at 10:20.
	e := f.wrong(t)
	if !e.Locked || e.Refused || e.RetryAfter != 11*time.Minute ||
		e.Message() != "Too many wrong PINs. Try again after 10:20 AM." {
		t.Fatalf("the fifth wrong PIN: %+v %q", e, e.Message())
	}
	// Locked: the same answer whatever PIN is sent, and a 429.
	f.clk.Advance(5 * time.Minute)
	for _, pin := range []string{"1234", "0000", "5555"} {
		_, _, err := f.svc.StartPIN(t.Context(), f.device.ID, pin, false)
		e, ok := errors.AsType[*auth.PinError](err)
		if !ok || !e.Refused || e.RetryAfter != 6*time.Minute ||
			e.Message() != "Too many wrong PINs. Try again after 10:20 AM." {
			t.Fatalf("PIN %s while locked: %v", pin, err)
		}
	}
	// A second before 10:20 still locked; at 10:20 one try, and only one.
	f.clk.Set(start.Add(15*time.Minute - time.Second))
	if e := f.wrong(t); !e.Refused {
		t.Fatalf("a second early: %+v", e)
	}
	f.clk.Set(start.Add(15 * time.Minute))
	if e := f.wrong(t); !e.Locked || e.Refused || e.RetryAfter != time.Minute {
		t.Fatalf("the one try that opened: %+v", e)
	}
	// Fifteen quiet minutes and the window is empty.
	f.clk.Advance(auth.PinShortWindow)
	if e := f.wrong(t); e.Locked || e.TriesLeft != 4 {
		t.Fatalf("after a quiet quarter hour: %+v", e)
	}
}

// A parent's right PIN empties the 15 minutes, not the day; a kid's empties
// nothing.
func TestAParentsRightPINClearsOnlyTheShortWindow(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		right     guess
		triesLeft int
	}{
		{"a parent signs in", guess{pin: "1234"}, 4},
		{"a parent's PIN where a parent is needed", guess{pin: "1234", how: "parent-only"}, 4},
		{"a parent's PIN in the header", guess{pin: "1234", how: "header"}, 4},
		{"a kid signs in", guess{pin: "2468"}, 0},
		{"a kid's PIN where a parent is needed", guess{pin: "2468", how: "parent-only"}, 0},
		{"a kid's PIN in the header", guess{pin: "2468", how: "header"}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, start)
			if err := f.svc.SetPIN(t.Context(), f.fi.ID, "2468"); err != nil {
				t.Fatal(err)
			}
			for range 4 {
				f.wrong(t)
			}
			if err := f.try(t, tc.right); counted(err) {
				t.Fatalf("a right PIN was counted: %v", err)
			}
			e := f.wrong(t)
			if tc.triesLeft == 0 {
				if !e.Locked {
					t.Fatalf("a kid's PIN bought a guess: %+v", e)
				}
				return
			}
			if e.Locked || e.TriesLeft != tc.triesLeft {
				t.Fatalf("after the right PIN: %+v", e)
			}
		})
	}

	// And the day is not emptied by a parent: 20 wrong in a day, with the
	// parent signing in after every four, locks the wall.
	f := newFixture(t, start)
	for round := range 5 {
		for range 3 {
			f.wrong(t)
		}
		if e := f.wrong(t); round < 4 && e.Locked {
			t.Fatalf("round %d: locked before the day was full: %+v", round, e)
		} else if round == 4 && (!e.Locked || !e.Day) {
			t.Fatalf("the 20th wrong PIN in a day: %+v", e)
		}
		if round < 4 {
			f.signIn(t)
		}
		f.clk.Advance(time.Minute)
	}
	_, _, err := f.svc.StartPIN(t.Context(), f.device.ID, "1234", false)
	if e, ok := errors.AsType[*auth.PinError](err); !ok || !e.Refused || !e.Day {
		t.Fatalf("a parent's PIN after 20 wrong in a day: %v", err)
	}
}

// The day's cap: the 20th wrong PIN in a day locks until the first is a day
// old, says so with the day, and tells the parents once.
func TestTheDayWindowTellsTheParentsOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	var (
		mu   sync.Mutex
		told []int
	)
	f.svc.OnPinDayFull(func(_ context.Context, deviceID int64, misses int) {
		mu.Lock()
		defer mu.Unlock()
		if deviceID != f.device.ID {
			t.Errorf("told about device %d", deviceID)
		}
		told = append(told, misses)
	})
	fill := func() *auth.PinError {
		var last *auth.PinError
		for {
			e := f.wrong(t)
			if e.Refused {
				f.clk.Advance(e.RetryAfter)
				continue
			}
			last = e
			if e.Locked && e.Day {
				return last
			}
		}
	}
	e := fill()
	// The first miss was at 10:05 AM today; it ages out at 10:05 AM tomorrow.
	if e.Message() != "Too many wrong PINs on this screen. Try again after 10:05 AM on Tue, Dec 15, or unlock it from Admin on another device." {
		t.Fatalf("the day's sentence: %q", e.Message())
	}
	if len(told) != 1 || told[0] != auth.PinDayTries {
		t.Fatalf("told %v, want once with %d", told, auth.PinDayTries)
	}
	// It slides: a day after the first five (10:05), those five have aged
	// out and five tries are back, and filling again inside the day the
	// parents were told does not tell them again.
	f.clk.Set(start.Add(auth.PinDayWindow))
	for i := range 5 {
		e := f.wrong(t)
		if i < 4 && e.Locked {
			t.Fatalf("try %d a day later: %+v", i, e)
		}
		if i == 4 && (!e.Locked || !e.Day) {
			t.Fatalf("the fifth try a day later: %+v", e)
		}
	}
	if len(told) != 1 {
		t.Fatalf("told again inside the window: %v", told)
	}

	// A parent unlocks it from another device: it takes PINs at once, and
	// the next fill tells them again.
	if _, err := f.svc.UnlockPIN(t.Context(), f.device.ID); err != nil {
		t.Fatal(err)
	}
	if locks, err := f.svc.PinLocks(t.Context()); err != nil || len(locks) != 0 {
		t.Fatalf("locks after an unlock: %v %v", locks, err)
	}
	f.signIn(t)
	fill()
	if len(told) != 2 {
		t.Fatalf("told %v after an unlock and a new fill, want twice", told)
	}
	// Two days on, it is quiet again on its own.
	f.clk.Advance(2 * auth.PinDayWindow)
	if e := f.wrong(t); e.Locked || e.TriesLeft != 4 {
		t.Fatalf("two days later: %+v", e)
	}
	if _, err := f.svc.UnlockPIN(t.Context(), 999999); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("unlocking no device: %v", err)
	}
}

// PinLocks names a device with either window full, and when it opens.
func TestPinLocksNamesLockedScreens(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	for range 5 {
		f.wrong(t)
	}
	locks, err := f.svc.PinLocks(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if until, ok := locks[f.device.ID]; !ok || !until.Equal(start.Add(auth.PinShortWindow)) || len(locks) != 1 {
		t.Fatalf("locks %v", locks)
	}
	f.clk.Advance(auth.PinShortWindow)
	if locks, _ := f.svc.PinLocks(t.Context()); len(locks) != 0 {
		t.Fatalf("locks once open: %v", locks)
	}
}

// 50 guesses at once on one wall, half wrong and half a kid's right PIN: a
// wall with no misses counts exactly five wrong ones, and a wall with four
// already counts one more and no more.
func TestPinGuessesInParallelAreExact(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		alreadyMiss int
		want        int
	}{
		{"from no misses", 0, auth.PinShortTries},
		{"from four misses", 4, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, start)
			if err := f.svc.SetPIN(t.Context(), f.fi.ID, "2468"); err != nil {
				t.Fatal(err)
			}
			for range tc.alreadyMiss {
				f.wrong(t)
			}
			errs := burst(50, func(i int) error {
				pin := "2468"
				if i%2 == 0 {
					pin = "0000"
				}
				_, _, err := f.svc.StartPIN(t.Context(), f.device.ID, pin, false)
				return err
			})
			n := 0
			for _, err := range errs {
				if counted(err) {
					n++
				}
			}
			if n != tc.want {
				t.Fatalf("%d wrong PINs counted, want exactly %d", n, tc.want)
			}
		})
	}
}

// A person whose PIN matched but who was made inactive, or given a new PIN,
// before the result is recorded: the same answer and the same count as a
// wrong PIN, on every path. No 403, no free try.
func TestAChangeAfterTheMatchIsAWrongPIN(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		how    string
		change func(t *testing.T, f *fixture)
	}{
		{"a parent made inactive, at sign-in", "sign-in", deactivateAlex},
		{"a parent made inactive, where a parent is needed", "parent-only", deactivateAlex},
		{"a parent made inactive, in the header", "header", deactivateAlex},
		{"a parent given a new PIN, in the header", "header", func(t *testing.T, f *fixture) {
			t.Helper()
			if err := f.svc.SetPIN(t.Context(), f.alex.ID, "8642"); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, start)
			f.wrong(t)
			once := sync.Once{}
			auth.SetAfterHash(f.svc, func(int64) { once.Do(func() { tc.change(t, f) }) })
			err := f.try(t, guess{pin: "1234", how: tc.how})
			auth.SetAfterHash(f.svc, nil)
			e, ok := errors.AsType[*auth.PinError](err)
			// SetPIN forgets every miss, so a new PIN leaves this one alone.
			want := 3
			if tc.name == "a parent given a new PIN, in the header" {
				want = 4
			}
			if !ok || e.Refused || e.Locked || e.TriesLeft != want || errors.Is(err, auth.ErrNotParent) {
				t.Fatalf("got %v, want a wrong PIN with %d tries left", err, want)
			}
		})
	}
}

func deactivateAlex(t *testing.T, f *fixture) {
	t.Helper()
	_, err := personUpdate(t.Context(), f.db, f.alex.ID, store.PersonParams{
		Name: "Alex", Initial: "A", Color: "#9ec9ff", Role: auth.RoleParent, SortOrder: 1, Active: false,
	})
	if err != nil {
		t.Fatal(err)
	}
}

// A removed screen is a soft revoke, so its rows stay. Unlocking it is a 404
// that writes nothing: its misses and the mark that the parents were told
// are as they were. An unknown id is a 404 too, and a live screen unlocks.
func TestUnlockPINWritesNothingForAGoneScreen(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	for range 3 {
		f.wrong(t)
	}
	told := start.Add(time.Minute)
	err := f.db.InTx(ctx, func(tx store.Tx) error {
		th, err := f.db.PinThrottleLockTx(ctx, tx, f.device.ID, start.Add(-time.Hour))
		if err != nil {
			return err
		}
		th.DayToldAt = &told
		return f.db.PinThrottleSaveTx(ctx, tx, th)
	})
	if err != nil {
		t.Fatal(err)
	}
	state := func() (int, *time.Time) {
		var th store.PinThrottle
		err := f.db.InTx(ctx, func(tx store.Tx) error {
			var err error
			th, err = f.db.PinThrottleLockTx(ctx, tx, f.device.ID, start.Add(-time.Hour))
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return len(th.Misses), th.DayToldAt
	}
	if n, at := state(); n != 3 || at == nil {
		t.Fatalf("before: %d misses, told %v", n, at)
	}

	if _, err := f.db.DeviceRevoke(ctx, f.device.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.UnlockPIN(ctx, f.device.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("unlocking a removed screen: %v", err)
	}
	if n, at := state(); n != 3 || at == nil {
		t.Fatalf("after: %d misses, told %v; a removed screen was written to", n, at)
	}
}

// A live screen with misses unlocks: they go, and so does the mark.
func TestUnlockPINClearsALiveScreen(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	for range 3 {
		f.wrong(t)
	}
	d, err := f.svc.UnlockPIN(t.Context(), f.device.ID)
	if err != nil || d.ID != f.device.ID {
		t.Fatalf("unlock: %+v %v", d, err)
	}
	if e := f.wrong(t); e.TriesLeft != 4 {
		t.Fatalf("after an unlock: %+v", e)
	}
}
