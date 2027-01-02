package app

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// TestSealCheckFromTheHost: the command prints one line of counts per table
// and fails when the key is missing or a row does not open. It never prints
// the key or a value.
func TestSealCheckFromTheHost(t *testing.T) {
	t.Parallel()
	const (
		sealedWith = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
		otherKey   = "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE="
	)
	for _, tc := range []struct {
		name    string
		key     string
		want    string
		wantErr string
	}{
		{
			name: "right key", key: sealedWith,
			want: "integration_secrets: 1 opened, 0 failed\nintegration_accounts: 0 opened, 0 failed\npush_subscriptions: 0 opened, 0 failed\n",
		},
		{
			name: "wrong key", key: otherKey,
			want:    "integration_secrets: 0 opened, 1 failed\nintegration_accounts: 0 opened, 0 failed\npush_subscriptions: 0 opened, 0 failed\n",
			wantErr: "seal check: 1 sealed rows did not open with INTEGRATIONS_SEAL_KEY",
		},
		{name: "no key", key: "", wantErr: "seal check: INTEGRATIONS_SEAL_KEY is not set"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			db := storetest.Open(t)
			sealer, err := outside.NewRuntime("test", sealedWith)
			if err != nil {
				t.Fatal(err)
			}
			secret, err := sealer.Seal("typed:example:TOKEN", outside.NewSecret("s3cret"))
			if err != nil {
				t.Fatal(err)
			}
			if err := db.IntegrationSecretSet(ctx, "example", "TOKEN", secret, nil); err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			c := CLI{Version: "test", Log: slog.New(slog.DiscardHandler), Out: &out}
			err = c.sealCheck(ctx, db, tc.key)
			gotErr := ""
			if err != nil {
				gotErr = err.Error()
			}
			if out.String() != tc.want || gotErr != tc.wantErr {
				t.Fatalf("printed %q, %q; want %q, %q", out.String(), gotErr, tc.want, tc.wantErr)
			}
			for _, never := range []string{sealedWith, otherKey, "s3cret", secret} {
				if strings.Contains(out.String()+gotErr, never) {
					t.Fatal("the check printed a key or a value")
				}
			}
		})
	}
}
