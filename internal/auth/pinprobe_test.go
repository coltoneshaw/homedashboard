package auth_test

import (
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

func parentAsker(f *fixture) auth.Principal {
	return auth.Principal{Kind: auth.KindPIN, DeviceID: f.device.ID, PersonID: f.alex.ID, Role: auth.RoleParent}
}

func TestSetPINByCountsTakenTries(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	by := parentAsker(f)

	// Four tries at a taken PIN answer "taken"; the fifth locks the asker.
	for i := range 5 {
		if err := f.svc.SetPINBy(ctx, by, f.fi.ID, "1234"); !errors.Is(err, auth.ErrPinTaken) {
			t.Fatalf("try %d: %v, want taken", i+1, err)
		}
	}
	err := f.svc.SetPINBy(ctx, by, f.fi.ID, "1234")
	if e, ok := errors.AsType[*auth.PinError](err); !ok || !e.Refused || !e.Locked {
		t.Fatalf("sixth try: %v, want a refusal with a lock", err)
	}
	// Locked means a free PIN is refused too, so the lock says nothing.
	err = f.svc.SetPINBy(ctx, by, f.fi.ID, "7391")
	if e, ok := errors.AsType[*auth.PinError](err); !ok || !e.Refused {
		t.Fatalf("a free PIN while locked: %v", err)
	}
	// Another device is its own asker.
	other := auth.Principal{Kind: auth.KindPIN, DeviceID: f.device.ID + 100, PersonID: f.alex.ID, Role: auth.RoleParent}
	if err := f.svc.SetPINBy(ctx, other, f.fi.ID, "1234"); !errors.Is(err, auth.ErrPinTaken) {
		t.Fatalf("another asker: %v", err)
	}
}

func TestSetPINByFreePinsAreNotCounted(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	by := parentAsker(f)
	for _, pin := range []string{"7391", "7392", "7393", "7394", "7395", "7396", "7397"} {
		if err := f.svc.SetPINBy(ctx, by, f.fi.ID, pin); err != nil {
			t.Fatalf("free PIN %s: %v", pin, err)
		}
	}
	// A taken PIN is still the first try of five, not the eighth.
	if err := f.svc.SetPINBy(ctx, by, f.fi.ID, "1234"); !errors.Is(err, auth.ErrPinTaken) {
		t.Fatalf("taken after free tries: %v", err)
	}
}

func TestSetPINByParallelTriesStayUnderTheLimit(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	by := parentAsker(f)
	errs := burst(12, func(int) error { return f.svc.SetPINBy(t.Context(), by, f.fi.ID, "1234") })
	taken := 0
	for _, err := range errs {
		switch {
		case errors.Is(err, auth.ErrPinTaken):
			taken++
		case func() bool { e, ok := errors.AsType[*auth.PinError](err); return ok && e.Refused }():
		default:
			t.Fatalf("unexpected: %v", err)
		}
	}
	if taken > 5 {
		t.Fatalf("%d taken answers at once, the limit is 5", taken)
	}
}

func TestSetPINAtOnceToTheSameValue(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	kids := make([]store.Person, 0, 4)
	for _, name := range []string{"Kid A", "Kid B", "Kid C", "Kid D"} {
		p, err := f.db.PersonCreate(ctx, store.PersonParams{
			Name: name, Initial: "K", Color: "#" + map[string]string{"Kid A": "aa11aa", "Kid B": "bb22bb", "Kid C": "cc33cc", "Kid D": "dd44dd"}[name],
			Role: auth.RoleKid, SortOrder: 20, Active: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		kids = append(kids, p)
	}
	errs := burst(len(kids), func(i int) error { return f.svc.SetPIN(ctx, kids[i].ID, "5555") })
	wins := 0
	for _, err := range errs {
		switch {
		case err == nil:
			wins++
		case errors.Is(err, auth.ErrPinTaken):
		default:
			t.Fatalf("unexpected: %v", err)
		}
	}
	if wins != 1 {
		t.Fatalf("%d people got the same PIN, want exactly 1", wins)
	}
	people, err := f.db.PeopleList(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	have := 0
	for i := range people {
		if people[i].PinHash == nil {
			continue
		}
		if ok, _ := auth.VerifyPIN("5555", *people[i].PinHash); ok {
			have++
		}
	}
	if have != 1 {
		t.Fatalf("%d people hold 5555, want 1", have)
	}
}
