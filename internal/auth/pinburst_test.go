package auth_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// burst runs n calls at once and returns their errors.
func burst(n int, call func(i int) error) []error {
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { errs[i] = call(i) })
	}
	wg.Wait()
	return errs
}

func TestPinBurstRightPinAllSucceed(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		devices int
		people  int
		signIns int
	}{
		{"one person on one device", 1, 1, 12},
		{"one person on many devices", 12, 1, 12},
		{"several people on one device", 1, 4, 12},
		{"several people on many devices", 6, 4, 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, start)
			pins := []string{"1234"}
			for i := 1; i < tc.people; i++ {
				p, err := f.db.PersonCreate(t.Context(), store.PersonParams{
					Name: fmt.Sprintf("Kid %d", i), Initial: "P", Color: fmt.Sprintf("#9be7%02x", i), Role: auth.RoleKid, SortOrder: 10 + i, Active: true,
				})
				if err != nil {
					t.Fatal(err)
				}
				pin := "20" + string(rune('0'+i)) + "7"
				if err := f.svc.SetPIN(t.Context(), p.ID, pin); err != nil {
					t.Fatal(err)
				}
				pins = append(pins, pin)
			}
			devices := []int64{f.device.ID}
			for i := 1; i < tc.devices; i++ {
				_, code, err := f.svc.DeviceAdd(t.Context(), store.DeviceParams{Name: fmt.Sprintf("Tablet %d", i), Kind: "browser"})
				if err != nil {
					t.Fatal(err)
				}
				d, _, err := f.svc.EnrollDevice(t.Context(), code, false)
				if err != nil {
					t.Fatal(err)
				}
				devices = append(devices, d.ID)
			}
			errs := burst(tc.signIns, func(i int) error {
				_, _, err := f.svc.StartPIN(t.Context(), devices[i%len(devices)], pins[i%len(pins)], false)
				return err
			})
			for i, err := range errs {
				if err != nil {
					t.Errorf("sign-in %d: %v", i, err)
				}
			}
		})
	}
}

func TestPinBurstWrongGuessesAreCountedExactly(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	const n = 12
	errs := burst(n, func(int) error {
		_, _, err := f.svc.StartPIN(t.Context(), f.device.ID, "0000", false)
		return err
	})
	var wrong, locked int
	for _, err := range errs {
		pinErr, ok := errors.AsType[*auth.PinError](err)
		if !ok {
			t.Fatalf("got %v, want a *PinError", err)
		}
		if pinErr.Refused {
			locked++
		} else {
			wrong++
		}
	}
	if wrong != 5 || locked != n-5 {
		t.Fatalf("%d counted and %d refused, want 5 and %d", wrong, locked, n-5)
	}
	// The right PIN is refused while locked.
	if _, _, err := f.svc.StartPIN(t.Context(), f.device.ID, "1234", false); err == nil {
		t.Fatal("a locked device took a PIN")
	}
}

func TestPinBurstRightPinsBetweenWrongOnes(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	errs := burst(10, func(i int) error {
		pin := "1234"
		if i%2 == 0 {
			pin = "0000"
		}
		_, _, err := f.svc.StartPIN(t.Context(), f.device.ID, pin, false)
		return err
	})
	var counted int
	for _, err := range errs {
		if pinErr, ok := errors.AsType[*auth.PinError](err); ok && !pinErr.Refused {
			counted++
		}
	}
	if counted > 5 {
		t.Fatalf("%d wrong guesses were counted, the limit is 5", counted)
	}
}

// TestPinGuessIsOnePerDevice holds one guess inside its hash and shows that a
// second guess on the same device waits for it and one on another device does
// not: one guess per device is in flight, and nothing else is locked while it
// hashes. Then it shows the counts are exact once all of them finish.
func TestPinGuessIsOnePerDevice(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	_, code, err := f.svc.DeviceAdd(t.Context(), store.DeviceParams{Name: "Tablet 2", Kind: "browser"})
	if err != nil {
		t.Fatal(err)
	}
	other, _, err := f.svc.EnrollDevice(t.Context(), code, false)
	if err != nil {
		t.Fatal(err)
	}

	entered := make(chan int64, 8)
	release := make(chan struct{})
	auth.SetBeforeHash(f.svc, func(deviceID int64) {
		entered <- deviceID
		<-release
	})
	var wg sync.WaitGroup
	t.Cleanup(func() {
		close(release)
		wg.Wait()
	})
	// Two wrong guesses on one device and one on the other.
	for _, d := range []int64{f.device.ID, f.device.ID, other.ID} {
		wg.Go(func() { _, _, _ = f.svc.StartPIN(t.Context(), d, "0000", false) })
	}
	seen := map[int64]int{}
	for range 2 {
		select {
		case d := <-entered:
			seen[d]++
		case <-time.After(5 * time.Second):
			t.Fatalf("only %v reached the hash: another device waited on a hash", seen)
		}
	}
	if seen[f.device.ID] != 1 || seen[other.ID] != 1 {
		t.Fatalf("reached the hash per device: %v, want one each", seen)
	}
	// The second guess on the first device must not be hashing yet. (Real
	// time: it shows an absence, so it waits a moment.)
	select {
	case d := <-entered:
		t.Fatalf("a second guess on device %d reached the hash beside the first", d)
	case <-time.After(300 * time.Millisecond):
	}

	close(release)
	wg.Wait()
	release = make(chan struct{}) // the cleanup closes it again
	auth.SetBeforeHash(f.svc, nil)

	// 2 wrong guesses were counted on the first device and 1 on the other.
	for _, tc := range []struct {
		device    int64
		triesLeft int
	}{{f.device.ID, 2}, {other.ID, 3}} {
		_, _, err := f.svc.StartPIN(t.Context(), tc.device, "0000", false)
		pinErr, ok := errors.AsType[*auth.PinError](err)
		if !ok || pinErr.TriesLeft != tc.triesLeft {
			t.Errorf("device %d: got %v, want %d tries left", tc.device, err, tc.triesLeft)
		}
	}
}

// An unlock and wrong PINs on one screen at once never fail: each answer is
// a wrong PIN, a refusal while locked, or a clean unlock. A lock order that
// crossed would deadlock and one caller would get a database error.
func TestUnlockPINAndWrongPINsInParallelNeverFail(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	for round := range 25 {
		errs := burst(8, func(i int) error {
			if i%4 == 0 {
				_, err := f.svc.UnlockPIN(t.Context(), f.device.ID)
				return err
			}
			_, _, err := f.svc.StartPIN(t.Context(), f.device.ID, "0000", false)
			return err
		})
		for i, err := range errs {
			if err == nil {
				continue
			}
			if _, ok := errors.AsType[*auth.PinError](err); !ok {
				t.Fatalf("round %d call %d: %v, want a wrong PIN, a refusal or success", round, i, err)
			}
		}
	}
}

// A guess whose lock cannot be taken is a refusal of its own, ErrGuessBusy:
// nothing is looked at, counted or opened, a right PIN and a wrong one alike,
// by every way a PIN is checked. Once the lock works again the same PIN does.
func TestPinGuessLockThatCannotBeTakenOpensNothingAndCountsNothing(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		pin  string
		do   func(f *fixture, pin string) error
	}{
		{"sign in, a wrong PIN", "0000", func(f *fixture, pin string) error {
			_, _, err := f.svc.StartPIN(t.Context(), f.device.ID, pin, false)
			return err
		}},
		{"sign in, the right PIN", "1234", func(f *fixture, pin string) error {
			_, _, err := f.svc.StartPIN(t.Context(), f.device.ID, pin, false)
			return err
		}},
		{"sign in as one person, the right PIN", "1234", func(f *fixture, pin string) error {
			_, _, err := f.svc.StartPINFor(t.Context(), f.device.ID, f.alex.ID, pin)
			return err
		}},
		{"the pad, the right PIN", "1234", func(f *fixture, pin string) error {
			id := f.resolve(t, auth.Request{DeviceToken: f.deviceToken})
			_, _, err := f.svc.ActAsParent(t.Context(), id, pin)
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, start)
			auth.SetGuessLockFails(f.svc, func() error { return errors.New("no connection") })
			err := tc.do(f, tc.pin)
			if !errors.Is(err, auth.ErrGuessBusy) {
				t.Fatalf("got %v, want ErrGuessBusy", err)
			}
			if _, isPin := errors.AsType[*auth.PinError](err); isPin {
				t.Fatalf("a busy lock was answered as a wrong PIN: %v", err)
			}
			if got := missCount(t, f.db, f.clk.Now()); got != 0 {
				t.Fatalf("%d misses were counted", got)
			}
			if after := f.resolve(t, auth.Request{DeviceToken: f.deviceToken}).Principal; after.Kind != auth.KindDevice {
				t.Fatalf("a session opened: %+v", after)
			}
			auth.SetGuessLockFails(f.svc, nil)
			if err := tc.do(f, "1234"); err != nil {
				t.Fatalf("the right PIN once the lock works: %v", err)
			}
		})
	}
}
