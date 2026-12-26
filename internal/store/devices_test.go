package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func foundationDevice(t *testing.T, db *store.DB, name, tokenHash string) store.Device {
	t.Helper()
	d, err := db.DeviceCreate(t.Context(), store.DeviceParams{
		Name: name, Kind: "wall", LayoutMode: "auto", ColorScheme: "auto", TokenHash: tokenHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestDeviceLifecycle(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(foundationAt)
	db := storetest.OpenAt(t, clk)
	ctx := t.Context()

	wall := foundationDevice(t, db, "Living room wall", "hash-wall")
	if wall.IdleSeconds != nil || wall.LastSeenAt != nil || !wall.CreatedAt.Equal(foundationAt) {
		t.Fatalf("new device: %+v", wall)
	}
	phone := foundationDevice(t, db, "Alex's phone", "hash-phone")

	if _, err := db.DeviceCreate(ctx, store.DeviceParams{
		Name: "Living room wall", Kind: "wall", LayoutMode: "auto", ColorScheme: "auto", TokenHash: "hash-other",
	}); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("a second live device with the name should be ErrConflict, got %v", err)
	}

	idle := 120
	wall, err := db.DeviceUpdate(ctx, wall.ID, store.DeviceParams{
		Name: "Kitchen wall", Kind: "browser", IdleSeconds: &idle, LayoutMode: "stack", ColorScheme: "dark",
		TokenHash: "ignored-on-update",
	})
	if err != nil {
		t.Fatal(err)
	}
	if wall.Name != "Kitchen wall" || wall.Kind != "browser" || wall.IdleSeconds == nil || *wall.IdleSeconds != 120 ||
		wall.LayoutMode != "stack" || wall.ColorScheme != "dark" {
		t.Fatalf("after update: %+v", wall)
	}
	// The token did not move.
	if got, err := db.DeviceByTokenHash(ctx, "hash-wall"); err != nil || got.ID != wall.ID {
		t.Fatalf("update must not change the token: %+v %v", got, err)
	}

	clk.Advance(time.Minute)
	if err := db.DeviceTouch(ctx, wall.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := db.DeviceGet(ctx, wall.ID); got.LastSeenAt == nil || !got.LastSeenAt.Equal(foundationAt.Add(time.Minute)) {
		t.Fatalf("touch: %+v", got)
	}

	devices, err := db.DeviceList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 2 || devices[0].ID != phone.ID || devices[1].ID != wall.ID {
		t.Fatalf("list should be by name: %+v", devices)
	}

	// Rotating swaps the token; the old one is dead at once.
	if _, err := db.DeviceSetTokenHash(ctx, wall.ID, "hash-rotated"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DeviceByTokenHash(ctx, "hash-wall"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("the old token should match nothing, got %v", err)
	}
	if got, err := db.DeviceByTokenHash(ctx, "hash-rotated"); err != nil || got.ID != wall.ID {
		t.Fatalf("the new token should match: %+v %v", got, err)
	}

	// Revoking hides the device everywhere and frees its name.
	if _, err := db.DeviceRevoke(ctx, wall.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DeviceGet(ctx, wall.ID); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("DeviceGet after revoke: %v", err)
	}
	if _, err := db.DeviceByTokenHash(ctx, "hash-rotated"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("DeviceByTokenHash after revoke: %v", err)
	}
	if _, err := db.DeviceUpdate(ctx, wall.ID, store.DeviceParams{Name: "X", Kind: "wall", LayoutMode: "auto", ColorScheme: "auto"}); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("DeviceUpdate after revoke: %v", err)
	}
	if _, err := db.DeviceSetTokenHash(ctx, wall.ID, "hash-again"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("DeviceSetTokenHash after revoke: %v", err)
	}
	if _, err := db.DeviceRevoke(ctx, wall.ID); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("revoking twice: %v", err)
	}
	if list, _ := db.DeviceList(ctx); len(list) != 1 {
		t.Errorf("%d live devices, want 1", len(list))
	}
	reused := foundationDevice(t, db, "Kitchen wall", "hash-new-kitchen")
	if reused.ID == wall.ID {
		t.Fatal("a reused name should be a new device")
	}
}

func TestPinSessionsAndThrottle(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(foundationAt)
	db := storetest.OpenAt(t, clk)
	ctx := t.Context()
	alex := foundationPerson(t, db, "Alex", "parent", 1)
	wall := foundationDevice(t, db, "Living room wall", "hash-wall")

	open := func(tokenHash string) store.PinSession {
		t.Helper()
		var sess store.PinSession
		err := db.InTx(ctx, func(tx store.Tx) error {
			var err error
			sess, err = db.PinSessionCreateTx(ctx, tx, store.PinSessionParams{
				TokenHash: tokenHash, DeviceID: wall.ID, PersonID: alex.ID,
				ExpiresAt: clk.Now().Add(30 * time.Minute),
			})
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return sess
	}

	first := open("pin-1")
	if first.PersonRole != "parent" || !first.PersonActive || first.EndedAt != nil ||
		!first.CreatedAt.Equal(foundationAt) || !first.LastSeenAt.Equal(foundationAt) ||
		!first.ExpiresAt.Equal(foundationAt.Add(30*time.Minute)) {
		t.Fatalf("new session: %+v", first)
	}

	clk.Advance(time.Minute)
	if err := db.PinSessionTouch(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	got, err := db.PinSessionByTokenHash(ctx, "pin-1")
	if err != nil {
		t.Fatal(err)
	}
	if !got.LastSeenAt.Equal(foundationAt.Add(time.Minute)) || got.ID != first.ID {
		t.Fatalf("after touch: %+v", got)
	}
	if _, err := db.PinSessionByTokenHash(ctx, "no-such"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("unknown token: %v", err)
	}

	// Ending is idempotent, and an ended session is still found (the caller
	// decides what ended means).
	if err := db.PinSessionEnd(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.PinSessionEnd(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := db.PinSessionByTokenHash(ctx, "pin-1"); got.EndedAt == nil || !got.EndedAt.Equal(clk.Now()) {
		t.Fatalf("ended session: %+v", got)
	}

	// Ending by device and by person.
	open("pin-2")
	if err := db.InTx(ctx, func(tx store.Tx) error { return db.PinSessionEndForDeviceTx(ctx, tx, wall.ID) }); err != nil {
		t.Fatal(err)
	}
	if got, _ := db.PinSessionByTokenHash(ctx, "pin-2"); got.EndedAt == nil {
		t.Fatal("PinSessionEndForDeviceTx left the session open")
	}
	open("pin-3")
	if err := db.PinSessionEndForPerson(ctx, alex.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := db.PinSessionByTokenHash(ctx, "pin-3"); got.EndedAt == nil {
		t.Fatal("PinSessionEndForPerson left the session open")
	}

	// Revoking the device ends what is open on it.
	open("pin-4")
	if _, err := db.DeviceRevoke(ctx, wall.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := db.PinSessionByTokenHash(ctx, "pin-4"); got.EndedAt == nil {
		t.Fatal("revoking the device left its PIN session open")
	}

	// The throttle row appears on first use, keeps its misses and what is
	// saved, reads only misses after since, forgets old ones as a new one is
	// added, and goes when a PIN is set.
	phone := foundationDevice(t, db, "Phone", "hash-phone")
	now := clk.Now()
	day := now.Add(-24 * time.Hour)
	err = db.InTx(ctx, func(tx store.Tx) error {
		th, err := db.PinThrottleLockTx(ctx, tx, phone.ID, day)
		if err != nil {
			return err
		}
		if len(th.Misses) != 0 || th.ClearedThrough != nil || th.DayToldAt != nil {
			t.Errorf("a new throttle row should be clean: %+v", th)
		}
		var last store.PinMiss
		for _, at := range []time.Time{now.Add(-25 * time.Hour), now.Add(-2 * time.Hour), now.Add(-time.Minute)} {
			if last, err = db.PinMissAddTx(ctx, tx, phone.ID, at, now.Add(-48*time.Hour)); err != nil {
				return err
			}
		}
		if !last.At.Equal(now.Add(-time.Minute)) || last.DeviceID != phone.ID {
			t.Errorf("the miss added: %+v", last)
		}
		th.ClearedThrough, th.DayToldAt = &last.ID, &now
		return db.PinThrottleSaveTx(ctx, tx, th)
	})
	if err != nil {
		t.Fatal(err)
	}
	read := func(since time.Time) store.PinThrottle {
		t.Helper()
		var th store.PinThrottle
		err := db.InTx(ctx, func(tx store.Tx) error {
			var err error
			th, err = db.PinThrottleLockTx(ctx, tx, phone.ID, since)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return th
	}
	th := read(day)
	if len(th.Misses) != 2 || !th.Misses[0].At.Equal(now.Add(-2*time.Hour)) || th.ClearedThrough == nil ||
		*th.ClearedThrough != th.Misses[1].ID || th.DayToldAt == nil {
		t.Fatalf("saved throttle: %+v", th)
	}
	if got := read(now.Add(-72 * time.Hour)); len(got.Misses) != 3 {
		t.Fatalf("all three misses are kept until forgotten: %+v", got)
	}
	if misses, cleared, err := db.PinMissesSince(ctx, day); err != nil || len(misses) != 2 || cleared[phone.ID] != th.Misses[1].ID {
		t.Fatalf("PinMissesSince: %v %v %v", misses, cleared, err)
	}
	if n, err := db.PinMissesSweep(ctx, day); err != nil || n != 1 {
		t.Fatalf("sweep: %d %v", n, err)
	}
	err = db.InTx(ctx, func(tx store.Tx) error { return db.PinMissesClearDeviceTx(ctx, tx, phone.ID) })
	if err != nil {
		t.Fatal(err)
	}
	if got := read(day); len(got.Misses) != 0 || got.DayToldAt != nil {
		t.Fatalf("after an unlock: %+v", got)
	}
	err = db.InTx(ctx, func(tx store.Tx) error {
		_, err := db.PinMissAddTx(ctx, tx, phone.ID, now, day)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.PinThrottleClear(ctx); err != nil {
		t.Fatal(err)
	}
	if got := read(day); len(got.Misses) != 0 || got.ClearedThrough != nil {
		t.Fatalf("after clearing: %+v", got)
	}
}

func TestAPITokens(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(foundationAt)
	db := storetest.OpenAt(t, clk)
	ctx := t.Context()

	ha, err := db.APITokenCreate(ctx, store.APITokenParams{Name: "Home Assistant", Scope: "write", TokenHash: "hash-ha"})
	if err != nil {
		t.Fatal(err)
	}
	if ha.Scope != "write" || ha.LastUsedAt != nil || !ha.CreatedAt.Equal(foundationAt) {
		t.Fatalf("new token: %+v", ha)
	}
	if _, err := db.APITokenCreate(ctx, store.APITokenParams{Name: "Home Assistant", Scope: "read", TokenHash: "hash-2"}); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("a second live token with the name should be ErrConflict, got %v", err)
	}
	if _, err := db.APITokenCreate(ctx, store.APITokenParams{Name: "Backup", Scope: "admin", TokenHash: "hash-backup"}); err != nil {
		t.Fatal(err)
	}

	clk.Advance(time.Hour)
	if err := db.APITokenTouch(ctx, ha.ID); err != nil {
		t.Fatal(err)
	}
	got, err := db.APITokenByHash(ctx, "hash-ha")
	if err != nil {
		t.Fatal(err)
	}
	if got.LastUsedAt == nil || !got.LastUsedAt.Equal(foundationAt.Add(time.Hour)) {
		t.Fatalf("touch: %+v", got)
	}

	tokens, _ := db.APITokenList(ctx)
	if len(tokens) != 2 || tokens[0].Name != "Backup" || tokens[1].Name != "Home Assistant" {
		t.Fatalf("list should be by name: %+v", tokens)
	}

	if err := db.APITokenRevoke(ctx, ha.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.APITokenByHash(ctx, "hash-ha"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a revoked token should match nothing, got %v", err)
	}
	if err := db.APITokenRevoke(ctx, ha.ID); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("revoking twice: %v", err)
	}
	if tokens, _ := db.APITokenList(ctx); len(tokens) != 1 {
		t.Errorf("%d live tokens, want 1", len(tokens))
	}
	// The name is free again.
	if _, err := db.APITokenCreate(ctx, store.APITokenParams{Name: "Home Assistant", Scope: "read", TokenHash: "hash-3"}); err != nil {
		t.Fatalf("a revoked token's name should be reusable: %v", err)
	}
}

// A row that points at nothing is refused by its foreign key, and the store
// says so in its own words: no Postgres code leaves the package.
func TestAForeignKeyRefusalIsErrReferenced(t *testing.T) {
	t.Parallel()
	db := storetest.OpenAt(t, clock.Fixed(foundationAt))
	ctx := t.Context()
	alex := foundationPerson(t, db, "Alex", "parent", 1)

	err := db.InTx(ctx, func(tx store.Tx) error {
		_, err := db.PinSessionCreateTx(ctx, tx, store.PinSessionParams{
			TokenHash: "pin-orphan", DeviceID: 999_999, PersonID: alex.ID,
			ExpiresAt: foundationAt.Add(time.Hour),
		})
		return err
	})
	if !errors.Is(err, store.ErrReferenced) {
		t.Fatalf("a PIN session on a device that does not exist: %v, want ErrReferenced", err)
	}
	if errors.Is(err, store.ErrConflict) || errors.Is(err, store.ErrNotFound) {
		t.Fatalf("one refusal matched two errors: %v", err)
	}
}

func init() {
	// 00038_device_enrol_codes.sql: one code, on a device made for the round trip.
	registerRoundTrip("38_device_enrol_codes", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		d, err := db.DeviceCreate(ctx, store.DeviceParams{
			Name: "Round trip screen", Kind: "wall", LayoutMode: "auto", ColorScheme: "auto", TokenHash: "hash-round-trip-screen",
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := db.DeviceEnrollCodeAdd(ctx, d.ID, "hash-round-trip-code", foundationAt.Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
	})
}

func TestEnrollCodeRedeem(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(foundationAt)
	db := storetest.OpenAt(t, clk)
	ctx := t.Context()
	d := foundationDevice(t, db, "Hall", "hash-hidden")
	if err := db.DeviceEnrollCodeAdd(ctx, d.ID, "code-1", clk.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	// Until it is redeemed the device's token still stands.
	if _, err := db.DeviceByTokenHash(ctx, "hash-hidden"); err != nil {
		t.Fatalf("the token before a redeem: %v", err)
	}
	if _, err := db.DeviceEnrollRedeem(ctx, "code-1", "hash-new", false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DeviceByTokenHash(ctx, "hash-hidden"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("the old token after a redeem: %v", err)
	}
	if _, err := db.DeviceByTokenHash(ctx, "hash-new"); err != nil {
		t.Fatalf("the new token: %v", err)
	}
	if _, err := db.DeviceEnrollRedeem(ctx, "code-1", "hash-other", false); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a second redeem: %v", err)
	}
	// A newer code retires the one before it.
	_ = db.DeviceEnrollCodeAdd(ctx, d.ID, "code-2", clk.Now().Add(time.Hour))
	_ = db.DeviceEnrollCodeAdd(ctx, d.ID, "code-3", clk.Now().Add(time.Hour))
	if _, err := db.DeviceEnrollRedeem(ctx, "code-2", "hash-x", false); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a superseded code: %v", err)
	}
	clk.Advance(time.Hour)
	if _, err := db.DeviceEnrollRedeem(ctx, "code-3", "hash-x", false); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("an expired code: %v", err)
	}
}
