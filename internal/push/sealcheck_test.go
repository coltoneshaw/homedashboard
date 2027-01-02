package push

import (
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// TestSealCheckOpensEveryPhone: a kept subscription opens with the key it
// was sealed with, not with another, not when its keys are bound to another
// device, and there is no check without a key.
func TestSealCheckOpensEveryPhone(t *testing.T) {
	t.Parallel()
	const (
		sealedWith = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
		otherKey   = "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE="
	)
	for _, tc := range []struct {
		name        string
		key         string
		otherDevice bool
		want        kit.SealCount
		wantErr     error
	}{
		{name: "right key", key: sealedWith, want: kit.SealCount{Table: "push_subscriptions", Opened: 1}},
		{name: "wrong key", key: otherKey, want: kit.SealCount{Table: "push_subscriptions", Failed: 1}},
		{name: "bound to another device", key: sealedWith, otherDevice: true, want: kit.SealCount{Table: "push_subscriptions", Failed: 1}},
		{name: "no key", key: "", want: kit.SealCount{Table: "push_subscriptions"}, wantErr: outside.ErrNotConfigured},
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
			phone, err := db.DeviceCreate(ctx, store.DeviceParams{
				Name: "Phone", Kind: "browser", LayoutMode: "auto", ColorScheme: "auto", TokenHash: "phone-token",
			})
			if err != nil {
				t.Fatal(err)
			}
			keysFor := phone.ID
			if tc.otherDevice {
				keysFor++
			}
			endpoint, err := sealer.Seal(whose("endpoint", phone.ID), outside.NewSecret("https://push.example/abc"))
			if err != nil {
				t.Fatal(err)
			}
			keys, err := sealer.Seal(whose("keys", keysFor), outside.NewSecret(`{"p256dh":"x","auth":"y"}`))
			if err != nil {
				t.Fatal(err)
			}
			if err := db.PushSubscribe(ctx, &store.PushSubscriptionParams{
				DeviceID: phone.ID, PersonID: person.ID, EndpointSealed: endpoint, KeysSealed: keys,
				EndpointHash: "hash", Service: "google", VapidID: "0123456789abcdef",
			}); err != nil {
				t.Fatal(err)
			}

			checker, err := outside.NewRuntime("test", tc.key)
			if err != nil {
				t.Fatal(err)
			}
			got, err := SealCheck(store.ReadOnly(ctx), db, checker)
			if !errors.Is(err, tc.wantErr) || got != tc.want {
				t.Fatalf("got %+v, %v; want %+v, %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}
