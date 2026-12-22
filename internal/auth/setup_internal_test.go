package auth

import (
	"net/netip"
	"testing"
	"time"
)

var setupT0 = time.Date(2026, 12, 22, 18, 0, 0, 0, time.UTC)

// issued is a state with a live code, and the code.
func issued(t *testing.T) (*setupState, string) {
	t.Helper()
	st := newSetupState()
	code, _, ok, err := st.issue(setupT0)
	if err != nil || !ok {
		t.Fatalf("issue: %v %v", ok, err)
	}
	return st, code
}

func TestSetupCodeShape(t *testing.T) {
	t.Parallel()
	st, code := issued(t)
	if len(code) != 12 {
		t.Fatalf("code %q", code)
	}
	for _, r := range code {
		if !containsRune(codeAlphabet, r) {
			t.Fatalf("code %q has %q", code, r)
		}
	}
	if got := FormatSetupCode("K7QM3XPDHR4T"); got != "K7QM-3XPD-HR4T" {
		t.Fatalf("format %q", got)
	}
	// While one waits, nothing new is made; once it lapses, a different one.
	if _, _, again, _ := st.issue(setupT0.Add(time.Minute)); again {
		t.Fatal("a second code was issued while the first was live")
	}
	next, _, ok, _ := st.issue(setupT0.Add(SetupCodeLife))
	if !ok || next == code {
		t.Fatalf("no fresh code at the lapse: %v %q", ok, next)
	}
	if right, _ := st.try(setupT0.Add(SetupCodeLife), netip.MustParseAddr("203.0.113.1"), code); right {
		t.Fatal("the old code still works")
	}
}

func containsRune(s string, r rune) bool {
	for _, c := range s {
		if c == r {
			return true
		}
	}
	return false
}

func TestSetupTry(t *testing.T) {
	t.Parallel()
	a := netip.MustParseAddr("203.0.113.1")
	b := netip.MustParseAddr("198.51.100.9")
	for _, tc := range []struct {
		name string
		// run does things to a fresh state with a live code and returns the
		// verdict of the last try.
		run       func(st *setupState, code string) (bool, *ClaimLimitError)
		wantRight bool
		wantLimit bool
	}{
		{"the code, typed any way", func(st *setupState, code string) (bool, *ClaimLimitError) {
			return st.try(setupT0, a, " "+FormatSetupCode(code[:12])+" ")
		}, true, false},
		{"a dash swapped for a space", func(st *setupState, code string) (bool, *ClaimLimitError) {
			return st.try(setupT0, a, FormatSetupCode(code)[:4]+" "+FormatSetupCode(code)[5:])
		}, true, false},
		{"wrong", func(st *setupState, _ string) (bool, *ClaimLimitError) {
			return st.try(setupT0, a, "AAAA-AAAA-AAAA")
		}, false, false},
		{"lapsed", func(st *setupState, code string) (bool, *ClaimLimitError) {
			return st.try(setupT0.Add(SetupCodeLife), a, code)
		}, false, false},
		{"five wrong, then the right one, from one address", func(st *setupState, code string) (bool, *ClaimLimitError) {
			for range SetupAddressTries {
				st.try(setupT0, a, "AAAA-AAAA-AAAA")
			}
			return st.try(setupT0, a, code)
		}, false, true},
		{"five wrong, then the right one, from another address", func(st *setupState, code string) (bool, *ClaimLimitError) {
			for range SetupAddressTries {
				st.try(setupT0, a, "AAAA-AAAA-AAAA")
			}
			return st.try(setupT0, b, code)
		}, true, false},
		{"five wrong, the window passes", func(st *setupState, code string) (bool, *ClaimLimitError) {
			for range SetupAddressTries {
				st.try(setupT0, a, "AAAA-AAAA-AAAA")
			}
			return st.try(setupT0.Add(SetupAddressWindow), a, code)
		}, true, false},
		{"a wrong PIN counts with the wrong codes", func(st *setupState, code string) (bool, *ClaimLimitError) {
			for range SetupAddressTries {
				st.fail(setupT0, a)
			}
			return st.try(setupT0, a, code)
		}, false, true},
		{"a /64 is one address", func(st *setupState, code string) (bool, *ClaimLimitError) {
			for i := range SetupAddressTries {
				st.try(setupT0, netip.MustParseAddr("2001:db8:1:2::"+string(rune('1'+i))), "AAAA-AAAA-AAAA")
			}
			return st.try(setupT0, netip.MustParseAddr("2001:db8:1:2:ffff::1"), code)
		}, false, true},
		{"twenty wrong from many addresses kill the code", func(st *setupState, code string) (bool, *ClaimLimitError) {
			for i := range SetupCodeTries {
				st.try(setupT0, netip.AddrFrom4([4]byte{10, 0, byte(i / 4), byte(i % 4)}), "AAAA-AAAA-AAAA")
			}
			return st.try(setupT0, netip.MustParseAddr("192.0.2.77"), code)
		}, false, false},
		{"nineteen wrong do not", func(st *setupState, code string) (bool, *ClaimLimitError) {
			for i := range SetupCodeTries - 1 {
				st.try(setupT0, netip.AddrFrom4([4]byte{10, 0, byte(i / 4), byte(i % 4)}), "AAAA-AAAA-AAAA")
			}
			return st.try(setupT0, netip.MustParseAddr("192.0.2.77"), code)
		}, true, false},
		{"a spent code", func(st *setupState, code string) (bool, *ClaimLimitError) {
			st.spend()
			return st.try(setupT0, a, code)
		}, false, false},
		{"a forgotten code", func(st *setupState, code string) (bool, *ClaimLimitError) {
			st.forget()
			return st.try(setupT0, a, code)
		}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			st, code := issued(t)
			right, limit := tc.run(st, code)
			if right != tc.wantRight || (limit != nil) != tc.wantLimit {
				t.Fatalf("right=%v limit=%v, want right=%v limit=%v", right, limit, tc.wantRight, tc.wantLimit)
			}
			if limit != nil && (limit.RetryAfter <= 0 || limit.RetryAfter > SetupAddressWindow) {
				t.Fatalf("retry after %v", limit.RetryAfter)
			}
		})
	}
}

func TestSetupDeadCodeStaysDeadUntilItLapses(t *testing.T) {
	t.Parallel()
	st, code := issued(t)
	for i := range SetupCodeTries {
		st.try(setupT0, netip.AddrFrom4([4]byte{10, 0, byte(i / 4), byte(i % 4)}), "AAAA-AAAA-AAAA")
	}
	if _, _, ok, _ := st.issue(setupT0.Add(time.Minute)); ok {
		t.Fatal("a fresh code was issued before the dead one lapsed")
	}
	if right, _ := st.try(setupT0.Add(time.Minute), netip.MustParseAddr("192.0.2.1"), code); right {
		t.Fatal("a dead code worked")
	}
	if _, _, ok, _ := st.issue(setupT0.Add(SetupCodeLife)); !ok {
		t.Fatal("no fresh code at the lapse")
	}
}

func TestSetupAddressTableIsBounded(t *testing.T) {
	t.Parallel()
	st, _ := issued(t)
	for i := range setupAddressMax + 500 {
		st.fail(setupT0.Add(time.Duration(i)*time.Millisecond), netip.AddrFrom4([4]byte{byte(i >> 16), byte(i >> 8), byte(i), 1}))
	}
	if len(st.addrs) > setupAddressMax {
		t.Fatalf("%d addresses held", len(st.addrs))
	}
}

func TestSetupPINReservations(t *testing.T) {
	t.Parallel()
	a := netip.MustParseAddr("203.0.113.1")
	st, code := issued(t)
	for i := range SetupPINTries {
		if !st.reservePIN(setupT0, netip.AddrFrom4([4]byte{10, 0, 0, byte(i)})) {
			t.Fatalf("try %d was refused before the cap", i)
		}
		st.failPIN()
	}
	// The cap is reached: the code is dead, a right code from anywhere too.
	if right, _ := st.try(setupT0, a, code); right {
		t.Fatal("a code with five wrong PINs still works")
	}
	if st.reservePIN(setupT0, a) {
		t.Fatal("a try was allowed on a dead code")
	}

	// A right PIN is given back, so it does not count toward the cap.
	st, _ = issued(t)
	for range 3 * SetupPINTries {
		if !st.reservePIN(setupT0, a) {
			t.Fatal("a right PIN used up the cap")
		}
		st.refundPIN(setupT0, a)
	}
	if st.wrongPINs != 0 {
		t.Fatalf("wrongPINs %d", st.wrongPINs)
	}
}
