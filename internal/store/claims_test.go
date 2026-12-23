package store_test

import (
	"context"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func hash(s string) string { return strings.Repeat(s, 64)[:64] }

func init() {
	// 00044_device_claims.sql: a claim, and a parent's count of wrong codes.
	registerRoundTrip("44_device_claims", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		alex, err := db.PersonCreate(ctx, store.PersonParams{
			Name: "Claimant", Initial: "C", Color: "#9ec9ff", Role: "parent", SortOrder: 41, Active: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		err = db.InTx(ctx, func(tx store.Tx) error {
			_, _, err := db.DeviceClaimAddTx(ctx, tx, store.DeviceClaimParams{
				CodeHash: hash("a"), SecretHash: hash("b"), AskedFrom: netip.MustParseAddr("203.0.113.1"),
				AskedWith: "Chrome on Android", ExpiresAt: db.Now().Add(time.Hour),
			}, "", store.ClaimCaps{PerAddress: 2, House: 50})
			if err != nil {
				return err
			}
			_, err = db.ClaimThrottleLockTx(ctx, tx, alex.ID, time.Hour)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}

func addClaim(t *testing.T, db *store.DB, code, ip string, caps store.ClaimCaps) (*store.ClaimFull, error) {
	t.Helper()
	var full *store.ClaimFull
	err := db.InTx(t.Context(), func(tx store.Tx) error {
		var err error
		_, full, err = db.DeviceClaimAddTx(t.Context(), tx, store.DeviceClaimParams{
			CodeHash: hash(code), SecretHash: hash(code + "s"), AskedFrom: netip.MustParseAddr(ip), AskedWith: "Chrome",
			ExpiresAt: db.Now().Add(10 * time.Minute),
		}, "", caps)
		return err
	})
	return full, err
}

func TestClaimCapsAreCountedFromTheTable(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(foundationAt)
	db := storetest.OpenAt(t, clk)
	caps := store.ClaimCaps{PerAddress: 2, House: 3}
	for _, step := range []struct {
		code, ip string
		full     bool
	}{
		{"1", "203.0.113.1", false},
		{"2", "203.0.113.1", false},
		{"3", "203.0.113.1", true},
		{"4", "203.0.113.2", false},
		{"5", "203.0.113.3", true},
	} {
		full, err := addClaim(t, db, step.code, step.ip, caps)
		if err != nil || (full != nil) != step.full {
			t.Fatalf("%s from %s: full %v, err %v", step.code, step.ip, full, err)
		}
		if full != nil && !full.RetryAt.Equal(clk.Now().Add(10*time.Minute)) {
			t.Fatalf("retry at %v", full.RetryAt)
		}
	}
	// A code that is already stored is for the caller to draw again.
	if _, err := addClaim(t, db, "1", "203.0.113.9", store.ClaimCaps{PerAddress: 2, House: 50}); err == nil {
		t.Fatal("a repeated code was taken")
	}
	// Lapsed codes do not count.
	clk.Advance(11 * time.Minute)
	if full, err := addClaim(t, db, "6", "203.0.113.1", caps); err != nil || full != nil {
		t.Fatalf("after they lapsed: %v %v", full, err)
	}
}

func TestClaimCapCountsAnIPv6AddressAsItsSlash64(t *testing.T) {
	t.Parallel()
	db := storetest.OpenAt(t, clock.Fixed(foundationAt))
	caps := store.ClaimCaps{PerAddress: 2, House: 50}
	for _, step := range []struct {
		code, ip string
		full     bool
	}{
		{"1", "2001:db8:1:2::1", false},
		{"2", "2001:db8:1:2:aaaa::9", false},
		{"3", "2001:db8:1:2:bbbb::7", true},
		{"4", "2001:db8:1:3::1", false},
		{"5", "203.0.113.1", false},
	} {
		full, err := addClaim(t, db, step.code, step.ip, caps)
		if err != nil || (full != nil) != step.full {
			t.Fatalf("%s from %s: full %v, err %v", step.code, step.ip, full, err)
		}
	}
}

func TestClaimsSweep(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(foundationAt)
	db := storetest.OpenAt(t, clk)
	ctx := t.Context()
	caps := store.ClaimCaps{PerAddress: 50, House: 50}

	// At the start: a claim, a wrong-code count, an enroll code lapsed two
	// days ago and one that lapses in an hour.
	if _, err := addClaim(t, db, "old", "203.0.113.1", caps); err != nil {
		t.Fatal(err)
	}
	alex := foundationPerson(t, db, "Alex", "parent", 1)
	if err := db.InTx(ctx, func(tx store.Tx) error {
		_, err := db.ClaimThrottleLockTx(ctx, tx, alex.ID, time.Minute)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	device := foundationDevice(t, db, "Hall", "hash-hall")
	other := foundationDevice(t, db, "Den", "hash-den")
	if err := db.DeviceEnrollCodeAdd(ctx, device.ID, "enroll-1", foundationAt.Add(-48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := db.DeviceEnrollCodeAdd(ctx, other.ID, "enroll-2", clk.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	// Nearly three hours on: a claim that lapses ten minutes from then.
	clk.Advance(2*time.Hour + 50*time.Minute)
	if _, err := addClaim(t, db, "recent", "203.0.113.2", caps); err != nil {
		t.Fatal(err)
	}
	// Twenty minutes later the first has been lapsed for over two hours, the
	// second for ten minutes.
	clk.Advance(20 * time.Minute)

	n, err := db.ClaimsSweep(ctx)
	if err != nil {
		t.Fatal(err)
	}
	count := func(table string) string {
		t.Helper()
		rows, err := db.RowsForTest(ctx, `SELECT count(*)::text FROM `+table)
		if err != nil {
			t.Fatal(err)
		}
		return rows[0][0]
	}
	for table, want := range map[string]string{"device_claims": "1", "device_enroll_codes": "1", "claim_throttle": "0"} {
		if got := count(table); got != want {
			t.Errorf("%s has %s rows left, want %s", table, got, want)
		}
	}
	if n != 3 {
		t.Errorf("swept %d rows, want 3", n)
	}
}
