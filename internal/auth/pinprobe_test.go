package auth_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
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

// A pool of one or two connections must not stall PIN changes: the recheck
// under the pins lock reads through the transaction that holds it.
func TestSetPINAtOnceOnASmallPool(t *testing.T) {
	t.Parallel()
	for _, conns := range []string{"1", "2"} {
		t.Run(conns+" connections", func(t *testing.T) {
			t.Parallel()
			_, address := storetest.OpenWithURL(t)
			sep := "?"
			if strings.Contains(address, "?") {
				sep = "&"
			}
			ctx := t.Context()
			db, err := store.Open(ctx, address+sep+"pool_max_conns="+conns, nil, clock.System())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(db.Close)
			svc := auth.New(db, clock.System(), nil, auth.Config{PublicURL: "http://wall.test/", Params: tiny})

			const people = 6
			ids := make([]int64, 0, people)
			for i := range people {
				p, err := db.PersonCreate(ctx, store.PersonParams{
					Name: fmt.Sprintf("Kid %d", i), Initial: "K", Color: fmt.Sprintf("#%02x%02x%02x", 16*i+10, 20*i+30, 9*i+40),
					Role: auth.RoleKid, SortOrder: i + 1, Active: true,
				})
				if err != nil {
					t.Fatal(err)
				}
				ids = append(ids, p.ID)
			}
			ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()
			errs := burst(people, func(i int) error { return svc.SetPIN(ctx, ids[i], fmt.Sprintf("%04d", 1000+i)) })
			for i, err := range errs {
				if err != nil {
					t.Fatalf("person %d: %v", i, err)
				}
			}
		})
	}
}
