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
				d, _, err := f.svc.EnrolDevice(t.Context(), code)
				if err != nil {
					t.Fatal(err)
				}
				devices = append(devices, d.ID)
			}
			began := time.Now()
			errs := burst(tc.signIns, func(i int) error {
				_, _, err := f.svc.StartPIN(t.Context(), devices[i%len(devices)], pins[i%len(pins)], false)
				return err
			})
			for i, err := range errs {
				if err != nil {
					t.Errorf("sign-in %d: %v", i, err)
				}
			}
			if took := time.Since(began); took > 20*time.Second {
				t.Errorf("a burst of %d took %v", tc.signIns, took)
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
