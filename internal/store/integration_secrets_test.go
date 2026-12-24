package store_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("64_integration_secrets", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		if err := db.IntegrationSecretSet(ctx, "seerr", "API_KEY", "sealed", nil); err != nil {
			t.Errorf("set typed secret: %v", err)
		}
	})
}

func TestIntegrationSecrets(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	parent, err := db.PersonCreate(ctx, store.PersonParams{Name: "Alex", Initial: "A", Color: "#7b5cd6", Role: "parent"})
	if err != nil {
		t.Fatal(err)
	}

	if err := db.IntegrationSet(ctx, "seerr", map[string]string{"address": "http://a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.IntegrationChecked(ctx, "seerr", "", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := db.IntegrationSecretSet(ctx, "seerr", "API_KEY", "sealed-1", &parent.ID); err != nil {
		t.Fatal(err)
	}
	// A new secret forgets what was learned with the old one.
	if kept, err := db.Integration(ctx, "seerr"); err != nil || kept.CheckedAt != nil {
		t.Fatalf("after a set: %+v, %v", kept, err)
	}
	if err := db.IntegrationSecretSet(ctx, "seerr", "API_KEY", "sealed-2", &parent.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.IntegrationSecretSet(ctx, "immich", "API_KEY", "sealed-3", nil); err != nil {
		t.Fatal(err)
	}
	rows, err := db.IntegrationSecrets(ctx, "seerr")
	if err != nil || len(rows) != 1 || rows[0].Sealed != "sealed-2" || rows[0].SetBy == nil || *rows[0].SetBy != parent.ID {
		t.Fatalf("seerr's: %+v, %v", rows, err)
	}
	if all, err := db.IntegrationSecrets(ctx, ""); err != nil || len(all) != 2 {
		t.Fatalf("every one: %+v, %v", all, err)
	}

	cases := []struct {
		name    string
		key     string
		clear   bool
		cleared []string
	}{
		{"settings alone keep the keys", "seerr", false, nil},
		{"a moved address clears them", "seerr", true, []string{"API_KEY"}},
		{"nothing to clear is no error", "seerr", true, nil},
	}
	for _, tc := range cases {
		got, err := db.IntegrationSetClearing(ctx, tc.key, map[string]string{"address": "http://b"},
			func(map[string]string) (bool, error) { return tc.clear, nil })
		if err != nil || !slices.Equal(got, tc.cleared) {
			t.Fatalf("%s: cleared %v, %v", tc.name, got, err)
		}
	}
	if rows, _ := db.IntegrationSecrets(ctx, "immich"); len(rows) != 1 {
		t.Fatalf("another integration's key went too: %+v", rows)
	}

	found, err := db.IntegrationSecretClear(ctx, "immich", "API_KEY")
	if err != nil || !found {
		t.Fatalf("clear: %v, %v", found, err)
	}
	if found, err = db.IntegrationSecretClear(ctx, "immich", "API_KEY"); err != nil || found {
		t.Fatalf("clear again: %v, %v", found, err)
	}
}

// TestATypedKeyWaitsForAChangeOfSettings holds a change of settings open and
// shows that a key typed meanwhile does not get in until it is done. It
// waits for the database to show the write blocked on the row, so it is
// the exception to "no timing in tests".
func TestATypedKeyWaitsForAChangeOfSettings(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	if err := db.IntegrationSet(ctx, "seerr", map[string]string{"address": "http://a"}); err != nil {
		t.Fatal(err)
	}
	entered, release, typed := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	moved := make(chan error, 1)
	go func() {
		_, err := db.IntegrationSetClearing(ctx, "seerr", map[string]string{"address": "http://b"},
			func(kept map[string]string) (bool, error) {
				close(entered)
				<-release
				return kept["address"] != "http://b", nil
			})
		moved <- err
	}()
	<-entered
	go func() { typed <- db.IntegrationSecretSet(ctx, "seerr", "API_KEY", "sealed", nil) }()
	waitForABlockedWrite(t, db)
	select {
	case err := <-typed:
		t.Fatalf("a key was typed while the address was moving: %v", err)
	default:
	}
	close(release)
	if err := <-moved; err != nil {
		t.Fatal(err)
	}
	if err := <-typed; err != nil {
		t.Fatal(err)
	}
	rows, err := db.IntegrationSecrets(ctx, "seerr")
	if err != nil || len(rows) != 1 {
		t.Fatalf("the key typed after the move is for the new address and stays: %+v, %v", rows, err)
	}
}

// TestAClearWaitsForAChangeOfSettings holds a change of settings open and
// shows that a clear of a typed key does not get in until it is done, so the
// two take the row's lock before anything else and cannot deadlock. It
// waits until the database says the clear is waiting on the row, so it does
// not depend on how fast the box is.
func TestAClearWaitsForAChangeOfSettings(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	if err := db.IntegrationSet(ctx, "seerr", map[string]string{"address": "http://a"}); err != nil {
		t.Fatal(err)
	}
	if err := db.IntegrationSecretSet(ctx, "seerr", "API_KEY", "sealed", nil); err != nil {
		t.Fatal(err)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	moved, cleared := make(chan error, 1), make(chan error, 1)
	go func() {
		_, err := db.IntegrationSetClearing(ctx, "seerr", map[string]string{"address": "http://b"},
			func(map[string]string) (bool, error) {
				close(entered)
				<-release
				return true, nil
			})
		moved <- err
	}()
	<-entered
	go func() {
		_, err := db.IntegrationSecretClear(ctx, "seerr", "API_KEY")
		cleared <- err
	}()
	waitForABlockedWrite(t, db)
	select {
	case err := <-cleared:
		t.Fatalf("a key was cleared while the address was moving: %v", err)
	default:
	}
	close(release)
	if err := <-moved; err != nil {
		t.Fatal(err)
	}
	if err := <-cleared; err != nil {
		t.Fatal(err)
	}
	if rows, err := db.IntegrationSecrets(ctx, "seerr"); err != nil || len(rows) != 0 {
		t.Fatalf("no key is left: %+v, %v", rows, err)
	}
}

// What was learned about reaching a system is kept as a name of at most 32
// letters, a dot and another: the schema holds that as well as the parse.
func TestAMissingPermissionNameIsCappedInTheSchema(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	for _, tc := range []struct {
		name, missing string
		ok            bool
	}{
		{"a name", "asset.read", true},
		{"the longest", strings.Repeat("a", 32) + "." + strings.Repeat("b", 32), true},
		{"a part too long", strings.Repeat("a", 33) + ".read", false},
		{"the other part too long", "asset." + strings.Repeat("a", 33), false},
		{"markup", "<b>.read", false},
	} {
		_, err := db.IntegrationChecked(ctx, "immich", "Refused.", "missing_permission", tc.missing)
		if (err == nil) != tc.ok {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}

// waitForABlockedWrite polls, every 5 ms for up to 10 s, until a backend of
// this database is waiting on a lock: the other side of the test is then
// provably stuck behind the one holding the row, not just slow to start.
func waitForABlockedWrite(t *testing.T, db *store.DB) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		n, err := store.QueryOne(t.Context(), db, "count blocked", store.Value[int],
			`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`)
		if err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("no write ever waited on the row")
		}
		time.Sleep(5 * time.Millisecond)
	}
}
