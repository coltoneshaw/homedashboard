package kit

import (
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// Two seal keys: the one the rows were sealed with, and another.
const (
	sealedWith = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	otherKey   = "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE="
)

// TestSealCheckCountsWhatOpens: a typed secret and a connected account open
// with the key they were sealed with, not with another key, not when a
// sealed value is bound to another owner, and there is no check without a
// key at all.
func TestSealCheckCountsWhatOpens(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name         string
		key          string
		secretOwner  string
		accountOther bool
		want         []SealCount
		wantErr      error
	}{
		{
			name: "right key", key: sealedWith, secretOwner: "TOKEN",
			want: []SealCount{{"integration_secrets", 1, 0}, {"integration_accounts", 1, 0}},
		},
		{
			name: "wrong key", key: otherKey, secretOwner: "TOKEN",
			want: []SealCount{{"integration_secrets", 0, 1}, {"integration_accounts", 0, 1}},
		},
		{
			name: "bound to another name", key: sealedWith, secretOwner: "OTHER", accountOther: true,
			want: []SealCount{{"integration_secrets", 0, 1}, {"integration_accounts", 0, 1}},
		},
		{name: "no key", key: "", secretOwner: "TOKEN", wantErr: outside.ErrNotConfigured},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			db := storetest.Open(t)
			sealer, err := outside.NewRuntime("test", sealedWith)
			if err != nil {
				t.Fatal(err)
			}
			person, err := db.PersonCreate(ctx, store.PersonParams{Name: "Ada", Initial: "A", Color: "#a1b2c4", Role: "parent", Active: true})
			if err != nil {
				t.Fatal(err)
			}
			secret, err := sealer.Seal(typedWhose("example", tc.secretOwner), outside.NewSecret("s3cret"))
			if err != nil {
				t.Fatal(err)
			}
			if err := db.IntegrationSecretSet(ctx, "example", "TOKEN", secret, nil); err != nil {
				t.Fatal(err)
			}
			owner := person.ID
			if tc.accountOther {
				owner++
			}
			refresh, err := sealer.Seal(whose("example", owner), outside.NewSecret("refresh"))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.IntegrationAccountSave(ctx, "example", person.ID, refresh, "", false); err != nil {
				t.Fatal(err)
			}

			checker, err := outside.NewRuntime("test", tc.key)
			if err != nil {
				t.Fatal(err)
			}
			got, err := SealCheck(store.ReadOnly(ctx), db, checker)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error %v, want %v", err, tc.wantErr)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
			for n := range got {
				if got[n] != tc.want[n] {
					t.Fatalf("got %+v, want %+v", got, tc.want)
				}
			}
		})
	}
}
