package auth

import (
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

var setupT0 = time.Date(2026, 12, 22, 18, 0, 0, 0, time.UTC)

// A copy of the server: a service over a database, with a clock the test
// moves. Two of these over one database are two copies.
type setupCopy struct {
	svc *Service
	clk *clock.Manual
}

func newSetupCopy(t *testing.T) setupCopy {
	t.Helper()
	clk := clock.Fixed(setupT0)
	db := storetest.OpenAt(t, clk)
	return setupCopy{svc: New(db, clk, nil, Config{PublicURL: "http://wall.test/", Params: Params{Memory: 8, Time: 1, Threads: 1, KeyLen: 16, SaltLen: 8}}), clk: clk}
}

// issued is a copy with a live code, and the code.
func issued(t *testing.T) (setupCopy, string) {
	t.Helper()
	c := newSetupCopy(t)
	return c, tick(t, c.svc)
}

// tick runs the setup tick on a service and returns the code it printed, ""
// when it printed none.
func tick(t *testing.T, s *Service) string {
	t.Helper()
	var out strings.Builder
	if err := s.SetupTick(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	_, after, ok := strings.Cut(out.String(), "Setup code: ")
	if !ok {
		return ""
	}
	code, _, _ := strings.Cut(after, ".")
	return NormalizeClaimCode(code)
}

func try(t *testing.T, s *Service, addr, typed string) (bool, *ClaimLimitError) {
	t.Helper()
	right, limit, err := s.setupTry(t.Context(), netip.MustParseAddr(addr), typed)
	if err != nil {
		t.Fatal(err)
	}
	return right, limit
}

func TestSetupCodeShape(t *testing.T) {
	t.Parallel()
	c, code := issued(t)
	if len(code) != 12 {
		t.Fatalf("code %q", code)
	}
	for _, r := range code {
		if !strings.ContainsRune(codeAlphabet, r) {
			t.Fatalf("code %q has %q", code, r)
		}
	}
	if got := FormatSetupCode("K7QM3XPDHR4T"); got != "K7QM-3XPD-HR4T" {
		t.Fatalf("format %q", got)
	}
	// While one waits, nothing new is made; once it lapses, a different one.
	c.clk.Advance(time.Minute)
	if again := tick(t, c.svc); again != "" {
		t.Fatal("a second code was printed while the first was live")
	}
	c.clk.Advance(SetupCodeLife)
	next := tick(t, c.svc)
	if next == "" || next == code {
		t.Fatalf("no fresh code at the lapse: %q", next)
	}
	if right, _ := try(t, c.svc, "203.0.113.1", code); right {
		t.Fatal("the old code still works")
	}
}

func TestSetupTry(t *testing.T) {
	t.Parallel()
	const a, b, wrong = "203.0.113.1", "198.51.100.9", "AAAA-AAAA-AAAA"
	manyWrong := func(t *testing.T, s *Service, n int) {
		for i := range n {
			try(t, s, netip.AddrFrom4([4]byte{10, 0, byte(i / 4), byte(i % 4)}).String(), wrong)
		}
	}
	for _, tc := range []struct {
		name string
		// run does things to a copy with a live code and returns the verdict
		// of the last try.
		run       func(t *testing.T, c setupCopy, code string) (bool, *ClaimLimitError)
		wantRight bool
		wantLimit bool
	}{
		{"the code, typed any way", func(t *testing.T, c setupCopy, code string) (bool, *ClaimLimitError) {
			return try(t, c.svc, a, " "+FormatSetupCode(code)+" ")
		}, true, false},
		{"a dash swapped for a space", func(t *testing.T, c setupCopy, code string) (bool, *ClaimLimitError) {
			return try(t, c.svc, a, FormatSetupCode(code)[:4]+" "+FormatSetupCode(code)[5:])
		}, true, false},
		{"wrong", func(t *testing.T, c setupCopy, _ string) (bool, *ClaimLimitError) {
			return try(t, c.svc, a, wrong)
		}, false, false},
		{"lapsed", func(t *testing.T, c setupCopy, code string) (bool, *ClaimLimitError) {
			c.clk.Advance(SetupCodeLife)
			return try(t, c.svc, a, code)
		}, false, false},
		{"four wrong, then the right one, from one address", func(t *testing.T, c setupCopy, code string) (bool, *ClaimLimitError) {
			for range SetupAddressTries - 1 {
				try(t, c.svc, a, wrong)
			}
			return try(t, c.svc, a, code)
		}, true, false},
		{"five wrong, then the right one, from one address", func(t *testing.T, c setupCopy, code string) (bool, *ClaimLimitError) {
			for range SetupAddressTries {
				try(t, c.svc, a, wrong)
			}
			return try(t, c.svc, a, code)
		}, false, true},
		{"five wrong, then the right one, from another address", func(t *testing.T, c setupCopy, code string) (bool, *ClaimLimitError) {
			for range SetupAddressTries {
				try(t, c.svc, a, wrong)
			}
			return try(t, c.svc, b, code)
		}, true, false},
		{"five wrong, the window passes", func(t *testing.T, c setupCopy, code string) (bool, *ClaimLimitError) {
			for range SetupAddressTries {
				try(t, c.svc, a, wrong)
			}
			c.clk.Advance(SetupAddressWindow)
			return try(t, c.svc, a, code)
		}, true, false},
		{"a wrong PIN counts with the wrong codes", func(t *testing.T, c setupCopy, code string) (bool, *ClaimLimitError) {
			for range SetupAddressTries {
				if err := c.svc.setupFail(t.Context(), netip.MustParseAddr(a)); err != nil {
					t.Fatal(err)
				}
			}
			return try(t, c.svc, a, code)
		}, false, true},
		{"a /64 is one address", func(t *testing.T, c setupCopy, code string) (bool, *ClaimLimitError) {
			for i := range SetupAddressTries {
				try(t, c.svc, "2001:db8:1:2::"+string(rune('1'+i)), wrong)
			}
			return try(t, c.svc, "2001:db8:1:2:ffff::1", code)
		}, false, true},
		{"twenty wrong from many addresses kill the code", func(t *testing.T, c setupCopy, code string) (bool, *ClaimLimitError) {
			manyWrong(t, c.svc, SetupCodeTries)
			return try(t, c.svc, "192.0.2.77", code)
		}, false, false},
		{"nineteen wrong do not", func(t *testing.T, c setupCopy, code string) (bool, *ClaimLimitError) {
			manyWrong(t, c.svc, SetupCodeTries-1)
			return try(t, c.svc, "192.0.2.77", code)
		}, true, false},
		{"a forgotten code", func(t *testing.T, c setupCopy, code string) (bool, *ClaimLimitError) {
			if err := c.svc.setupForget(t.Context()); err != nil {
				t.Fatal(err)
			}
			return try(t, c.svc, a, code)
		}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, code := issued(t)
			right, limit := tc.run(t, c, code)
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
	c, code := issued(t)
	for i := range SetupCodeTries {
		try(t, c.svc, netip.AddrFrom4([4]byte{10, 0, byte(i / 4), byte(i % 4)}).String(), "AAAA-AAAA-AAAA")
	}
	c.clk.Advance(time.Minute)
	if again := tick(t, c.svc); again != "" {
		t.Fatal("a fresh code was printed before the dead one lapsed")
	}
	if right, _ := try(t, c.svc, "192.0.2.1", code); right {
		t.Fatal("a dead code worked")
	}
	c.clk.Advance(SetupCodeLife)
	if tick(t, c.svc) == "" {
		t.Fatal("no fresh code at the lapse")
	}
}

func TestSetupPINReservations(t *testing.T) {
	t.Parallel()
	a := netip.MustParseAddr("203.0.113.1")
	c, code := issued(t)
	ctx := t.Context()
	for i := range SetupPINTries {
		code, ok, err := c.svc.setupReservePIN(ctx, netip.AddrFrom4([4]byte{10, 0, 0, byte(i)}))
		if err != nil || !ok {
			t.Fatalf("try %d was refused before the cap: %v", i, err)
		}
		if err := c.svc.setupFailPIN(ctx, code); err != nil {
			t.Fatal(err)
		}
	}
	// The cap is reached: the code is dead, a right code from anywhere too.
	if right, _ := try(t, c.svc, a.String(), code); right {
		t.Fatal("a code with five wrong PINs still works")
	}
	if _, ok, _ := c.svc.setupReservePIN(ctx, a); ok {
		t.Fatal("a try was allowed on a dead code")
	}

	// A right PIN is given back, so it does not count toward the cap.
	c, _ = issued(t)
	for range 3 * SetupPINTries {
		code, ok, err := c.svc.setupReservePIN(ctx, a)
		if err != nil || !ok {
			t.Fatalf("a right PIN used up the cap: %v", err)
		}
		if err := c.svc.setupRefundPIN(ctx, a, code); err != nil {
			t.Fatal(err)
		}
	}
	// Nothing was left counted: the whole cap is still there.
	for i := range SetupPINTries {
		code, ok, err := c.svc.setupReservePIN(ctx, netip.AddrFrom4([4]byte{10, 0, 1, byte(i)}))
		if err != nil || !ok {
			t.Fatalf("try %d was refused after right PINs were given back: %v", i, err)
		}
		if err := c.svc.setupFailPIN(ctx, code); err != nil {
			t.Fatal(err)
		}
	}
}

// A try reserved against a code that was replaced since is not settled on the
// new one: neither the refund nor the failure reaches it.
func TestSetupPINSettlementsStayWithTheirCode(t *testing.T) {
	t.Parallel()
	a := netip.MustParseAddr("203.0.113.1")
	ctx := t.Context()
	c, _ := issued(t)
	old, ok, err := c.svc.setupReservePIN(ctx, a)
	if err != nil || !ok {
		t.Fatalf("reserve: %v %v", ok, err)
	}
	// A new leader replaces the code; the new code has taken no tries.
	c.svc.setupTicked.Store(false)
	if tick(t, c.svc) == "" {
		t.Fatal("no fresh code")
	}
	// The old try is refunded and failed against a code that is gone: the new
	// code keeps all of its tries.
	if err := c.svc.setupRefundPIN(ctx, a, old); err != nil {
		t.Fatal(err)
	}
	for range SetupPINTries - 1 {
		if err := c.svc.setupFailPIN(ctx, old); err != nil {
			t.Fatal(err)
		}
	}
	for i := range SetupPINTries {
		code, ok, err := c.svc.setupReservePIN(ctx, netip.AddrFrom4([4]byte{10, 0, 2, byte(i)}))
		if err != nil || !ok {
			t.Fatalf("try %d on the new code was refused: %v", i, err)
		}
		// Five tries is the cap, so only the last settlement kills it.
		if err := c.svc.setupFailPIN(ctx, code); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok, _ := c.svc.setupReservePIN(ctx, a); ok {
		t.Fatal("the new code took more than its five tries")
	}
}
