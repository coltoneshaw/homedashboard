package store_test

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// colorOf is a color of a test person's own, from their name: no two
// people share a color.
func colorOf(name string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	return fmt.Sprintf("#%06x", h.Sum32()&0xffffff)
}

func foundationPerson(t *testing.T, db *store.DB, name, role string, order int) store.Person {
	t.Helper()
	p, err := db.PersonCreate(t.Context(), store.PersonParams{
		Name: name, Initial: name[:1], Color: colorOf(name), Role: role, SortOrder: order, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPeopleLifecycle(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	birthday := dates.New(2016, time.January, 1)
	subject := "fi@example.test"
	fi, err := db.PersonCreate(ctx, store.PersonParams{
		Name: "Fi", Initial: "F", Color: "#9be7b8", Role: "kid",
		Birthday: &birthday, SSOSubject: &subject, SortOrder: 2, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if fi.Birthday == nil || *fi.Birthday != birthday {
		t.Fatalf("birthday came back as %v, want %v", fi.Birthday, birthday)
	}
	if fi.SSOSubject == nil || *fi.SSOSubject != subject || fi.HasPin() {
		t.Fatalf("unexpected person: %+v", fi)
	}
	alex := foundationPerson(t, db, "Alex", "parent", 1)
	if alex.Birthday != nil || alex.SSOSubject != nil {
		t.Fatalf("a person with no birthday or sign-in name should have neither: %+v", alex)
	}

	people, err := db.PeopleList(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(people) != 2 || people[0].Name != "Alex" || people[1].Name != "Fi" {
		t.Fatalf("list is not in sort order: %+v", people)
	}

	// Inactive people drop out of the active list and stay in the full one.
	fi, err = db.PersonUpdate(ctx, fi.ID, store.PersonParams{
		Name: "Fi", Initial: "PJ", Color: "#112233", Role: "kid", SortOrder: 5, Active: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if fi.Initial != "PJ" || fi.Active || fi.Birthday != nil || fi.SSOSubject != nil {
		t.Fatalf("update did not replace the details: %+v", fi)
	}
	if active, _ := db.PeopleList(ctx, true); len(active) != 1 {
		t.Fatalf("%d active people, want 1", len(active))
	}
	if all, _ := db.PeopleList(ctx, false); len(all) != 2 {
		t.Fatalf("%d people, want 2", len(all))
	}
	if n, _ := db.PeopleCount(ctx); n != 2 {
		t.Fatalf("count %d, want 2", n)
	}

	// Lookups.
	if got, err := db.PersonGet(ctx, alex.ID); err != nil || got.Name != "Alex" {
		t.Fatalf("PersonGet: %+v %v", got, err)
	}
	if got, err := db.PersonByName(ctx, "Alex"); err != nil || got.ID != alex.ID {
		t.Fatalf("PersonByName: %+v %v", got, err)
	}
	if _, err := db.PersonBySSOSubject(ctx, subject); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a cleared sign-in name should match nobody, got %v", err)
	}

	// The PIN is set and cleared on its own.
	hash := "$argon2id$not-a-real-hash"
	if err := db.PersonSetPinHash(ctx, alex.ID, &hash); err != nil {
		t.Fatal(err)
	}
	if got, _ := db.PersonGet(ctx, alex.ID); !got.HasPin() || *got.PinHash != hash {
		t.Fatalf("PIN hash not stored: %+v", got)
	}
	if err := db.PersonSetPinHash(ctx, alex.ID, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := db.PersonGet(ctx, alex.ID); got.HasPin() {
		t.Fatal("PIN hash not cleared")
	}

	if err := db.PersonDelete(ctx, fi.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PersonGet(ctx, fi.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a deleted person should be gone, got %v", err)
	}
}

func TestPeopleErrors(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	alex := foundationPerson(t, db, "Alex", "parent", 1)
	jo := foundationPerson(t, db, "Jo", "parent", 2)

	// A color is one person's: a new person cannot take it, and nobody can change to it.
	if _, err := db.PersonCreate(ctx, store.PersonParams{
		Name: "Fi", Initial: "F", Color: alex.Color, Role: "kid", Active: true,
	}); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("a taken color: %v", err)
	}
	if _, err := db.PersonUpdate(ctx, jo.ID, store.PersonParams{
		Name: "Jo", Initial: "J", Color: alex.Color, Role: "parent", Active: true,
	}); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("changing to a taken color: %v", err)
	}

	if _, err := db.PersonCreate(ctx, store.PersonParams{
		Name: "Alex", Initial: "A", Color: "#112233", Role: "kid", Active: true,
	}); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("a duplicate name should be ErrConflict, got %v", err)
	}

	subject := "one@example.test"
	params := store.PersonParams{Name: "Alex", Initial: "A", Color: "#112233", Role: "parent", SSOSubject: &subject, Active: true}
	if _, err := db.PersonUpdate(ctx, alex.ID, params); err != nil {
		t.Fatal(err)
	}
	params.Name = "Jo"
	if _, err := db.PersonUpdate(ctx, jo.ID, params); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("a duplicate sign-in name should be ErrConflict, got %v", err)
	}
	if got, err := db.PersonBySSOSubject(ctx, subject); err != nil || got.ID != alex.ID {
		t.Fatalf("PersonBySSOSubject: %+v %v", got, err)
	}

	const nobody = 999_999
	if _, err := db.PersonGet(ctx, nobody); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("PersonGet: %v", err)
	}
	if _, err := db.PersonByName(ctx, "Nobody"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("PersonByName: %v", err)
	}
	if _, err := db.PersonUpdate(ctx, nobody, params); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("PersonUpdate: %v", err)
	}
	if err := db.PersonDelete(ctx, nobody, false); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("PersonDelete: %v", err)
	}
	if err := db.PersonSetPinHash(ctx, nobody, nil); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("PersonSetPinHash: %v", err)
	}

	// A CHECK the API also validates is still refused here, and is not one of
	// the four named errors: it means a handler let something through.
	_, err := db.PersonCreate(ctx, store.PersonParams{Name: "Loud", Initial: "L", Color: "#AABBCC", Role: "kid", Active: true})
	if err == nil || errors.Is(err, store.ErrConflict) || errors.Is(err, store.ErrNotFound) {
		t.Fatalf("an upper-case color should fail its CHECK, got %v", err)
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	st, err := db.SettingsGet(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.Timezone != "America/Chicago" || st.ResetWeekday != 7 || st.IdleSeconds != 90 ||
		st.DinnerTime != (dates.TimeOfDay{Hour: 18}) {
		t.Fatalf("defaults: %+v", st)
	}
	if st.Location().String() != "America/Chicago" {
		t.Fatalf("Location = %s", st.Location())
	}

	st, err = db.SettingsUpdate(ctx, store.SettingsParams{
		Timezone: "Europe/London", ResetWeekday: 1, DinnerTime: dates.TimeOfDay{Hour: 17, Minute: 30}, IdleSeconds: 120,
	})
	if err != nil {
		t.Fatal(err)
	}
	again, err := db.SettingsGet(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if again.Timezone != "Europe/London" || again.ResetWeekday != 1 || again.IdleSeconds != 120 ||
		again.DinnerTime.String() != "17:30" || !again.UpdatedAt.Equal(st.UpdatedAt) {
		t.Fatalf("after update: %+v", again)
	}

	// A zone name that no longer loads falls back to UTC instead of failing
	// every request.
	if loc := (store.Settings{Timezone: "Mars/Olympus"}).Location(); loc != time.UTC {
		t.Fatalf("unknown zone gave %s", loc)
	}

	if _, err := db.SettingsUpdate(ctx, store.SettingsParams{
		Timezone: "Europe/London", ResetWeekday: 9, DinnerTime: dates.TimeOfDay{Hour: 18}, IdleSeconds: 90,
	}); err == nil {
		t.Fatal("a reset weekday of 9 should fail its CHECK")
	}
}

func TestPillars(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	pillars, err := db.PillarList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(pillars) != 3 || pillars[0].Key != "financial" || pillars[1].Key != "physical" || pillars[2].Key != "relational" {
		t.Fatalf("pillars: %+v", pillars)
	}
}

func TestWorkerState(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := time.Date(2026, time.December, 14, 6, 0, 0, 0, time.UTC)

	if _, err := db.WorkerStateGet(ctx, "themes.tick"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a job with no state should be ErrNotFound, got %v", err)
	}
	if err := db.WorkerStateSet(ctx, "themes.tick", at, map[string]string{"key": "christmas"}); err != nil {
		t.Fatal(err)
	}
	ws, err := db.WorkerStateGet(ctx, "themes.tick")
	if err != nil {
		t.Fatal(err)
	}
	if !ws.LastRunAt.Equal(at) || string(ws.Data) != `{"key": "christmas"}` {
		t.Fatalf("state: %v %s", ws.LastRunAt, ws.Data)
	}

	// Set again replaces; nil data is an empty object.
	if err := db.WorkerStateSet(ctx, "themes.tick", at.Add(time.Minute), nil); err != nil {
		t.Fatal(err)
	}
	ws, _ = db.WorkerStateGet(ctx, "themes.tick")
	if !ws.LastRunAt.Equal(at.Add(time.Minute)) || string(ws.Data) != `{}` {
		t.Fatalf("after replace: %v %s", ws.LastRunAt, ws.Data)
	}

	if err := db.WorkerStateSet(ctx, "bad", at, func() {}); err == nil {
		t.Fatal("data that cannot be JSON should be refused")
	}
}

// SettingsUpdate never touches the phones' quiet hours. SettingsChange writes
// what it is given, so params built without them are an explicit off.
func TestSettingsWritesAndQuietHours(t *testing.T) {
	t.Parallel()
	params := store.SettingsParams{Timezone: "UTC", ResetWeekday: 1, IdleSeconds: 90, OnboardingStep: store.OnboardingDone}
	for _, tc := range []struct {
		name  string
		write func(ctx context.Context, db *store.DB) (store.Settings, error)
		on    bool
	}{
		{"an update leaves them", func(ctx context.Context, db *store.DB) (store.Settings, error) {
			return db.SettingsUpdate(ctx, params)
		}, true},
		{"a change that carries them", func(ctx context.Context, db *store.DB) (store.Settings, error) {
			return db.SettingsChange(ctx, func(cur store.Settings) (store.SettingsParams, error) {
				p := params
				p.PhoneQuiet = cur.PhoneQuiet
				return p, nil
			})
		}, true},
		{"a change without them", func(ctx context.Context, db *store.DB) (store.Settings, error) {
			return db.SettingsChange(ctx, func(store.Settings) (store.SettingsParams, error) { return params, nil })
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := tc.write(t.Context(), storetest.Open(t))
			if err != nil {
				t.Fatal(err)
			}
			if on := got.PhoneQuiet.From != nil && got.PhoneQuiet.To != nil; on != tc.on {
				t.Errorf("quiet hours on %v, want %v", on, tc.on)
			}
		})
	}
}
