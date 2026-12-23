package store_test

import (
	"context"
	"slices"
	"testing"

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
	if _, err := db.IntegrationChecked(ctx, "seerr", ""); err != nil {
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
		got, err := db.IntegrationSetClearing(ctx, tc.key, map[string]string{"address": "http://b"}, tc.clear)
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
