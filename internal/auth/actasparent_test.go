package auth_test

import (
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
)

// A parent's PIN for one request: the same steps as sign-in with
// parentOnly, and no session opened or ended.
func TestActAsParent(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// kidSignedIn puts Fi's session on the device first.
		kidSignedIn bool
		noDevice    bool
		pin         string
		want        error
		wantMessage string
	}{
		{name: "the bare wall, a parent's PIN", pin: "1234"},
		{name: "a kid signed in, a parent's PIN", kidSignedIn: true, pin: "1234"},
		{name: "a wrong PIN", pin: "0000", wantMessage: "Wrong PIN. 4 tries left."},
		{name: "a wrong PIN with a kid signed in", kidSignedIn: true, pin: "0000", wantMessage: "Wrong PIN. 4 tries left."},
		{name: "a kid's PIN", pin: "2468", want: auth.ErrNotParent},
		{name: "no device", noDevice: true, pin: "1234", want: auth.ErrNoDevice},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, start)
			ctx := t.Context()
			if err := f.svc.SetPIN(ctx, f.fi.ID, "2468"); err != nil {
				t.Fatal(err)
			}
			req := auth.Request{DeviceToken: f.deviceToken}
			if tc.kidSignedIn {
				token, _, err := f.svc.OpenPinSession(ctx, f.device.ID, f.fi.ID)
				if err != nil {
					t.Fatal(err)
				}
				req.PinToken = token
			}
			id := f.resolve(t, req)
			if tc.noDevice {
				id = auth.Identity{Principal: auth.Principal{Kind: auth.KindSSO, PersonID: f.fi.ID, Role: auth.RoleKid}}
			}

			got, err := f.svc.ActAsParent(ctx, id, tc.pin)
			switch {
			case tc.want != nil:
				if !errors.Is(err, tc.want) {
					t.Fatalf("err %v, want %v", err, tc.want)
				}
			case tc.wantMessage != "":
				pinErr, ok := errors.AsType[*auth.PinError](err)
				if !ok || pinErr.Message() != tc.wantMessage {
					t.Fatalf("err %v, want %q", err, tc.wantMessage)
				}
			default:
				if err != nil {
					t.Fatal(err)
				}
				want := auth.Principal{Kind: auth.KindPIN, DeviceID: f.device.ID, PersonID: f.alex.ID, Role: auth.RoleParent}
				if got.Principal != want || got.PinSession != nil || got.Device == nil || got.Device.ID != f.device.ID {
					t.Fatalf("got %+v with session %v", got.Principal, got.PinSession)
				}
			}

			// Whoever the device was, it still is: nothing opened or ended.
			after := f.resolve(t, req)
			if after.Principal != f.resolve(t, req).Principal {
				t.Fatal("resolving twice disagrees")
			}
			switch {
			case tc.kidSignedIn && (after.Principal.Kind != auth.KindPIN || after.Principal.PersonID != f.fi.ID):
				t.Errorf("the kid is no longer signed in: %+v", after.Principal)
			case !tc.kidSignedIn && after.Principal.Kind != auth.KindDevice:
				t.Errorf("the bare wall is now %+v", after.Principal)
			}
		})
	}
}

// Wrong PINs for one request and at sign-in are one count on the device,
// and the lock refuses both.
func TestActAsParentSharesTheThrottle(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	wall := f.resolve(t, auth.Request{DeviceToken: f.deviceToken})
	for range 3 {
		if _, err := f.svc.ActAsParent(ctx, wall, "0000"); err == nil {
			t.Fatal("a wrong PIN was taken")
		}
	}
	if e := f.wrong(t); e.Message() != "Wrong PIN. 1 try left." {
		t.Fatalf("at sign-in after three for a request: %q", e.Message())
	}
	_, err := f.svc.ActAsParent(ctx, wall, "0000")
	if pinErr, ok := errors.AsType[*auth.PinError](err); !ok || !pinErr.Locked || pinErr.Refused {
		t.Fatalf("the fifth: %v", err)
	}
	for name, try := range map[string]func() error{
		"for a request": func() error { _, err := f.svc.ActAsParent(ctx, wall, "1234"); return err },
		"at sign-in":    func() error { _, _, err := f.svc.StartPIN(ctx, f.device.ID, "1234", true); return err },
	} {
		if pinErr, ok := errors.AsType[*auth.PinError](try()); !ok || !pinErr.Refused {
			t.Errorf("the right PIN %s while locked: %v", name, try())
		}
	}
}
