package themes

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// The module's queries, against a real database: what they answer, and what
// the schema refuses. A module tests its queries like this, in its own
// package, each test on a database of its own.
func TestQueries(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	if shown, err := shownTheme(ctx, db); err != nil || shown != "" {
		t.Fatalf("nothing picked yet: %q, %v", shown, err)
	}
	if runs, err := listRuns(ctx, db); err != nil || len(runs) != 0 {
		t.Fatalf("no runs yet: %v, %v", runs, err)
	}

	december := run{Kind: byDates, Theme: "christmas", FromMonth: 12, FromDay: 1, ToMonth: 12, ToDay: 26}
	overNewYear := run{Kind: byDates, Theme: "christmas", FromMonth: 12, FromDay: 1, ToMonth: 1, ToDay: 1}
	for _, r := range []run{december, overNewYear} {
		if err := setRun(ctx, db, r, db.Now()); err != nil {
			t.Fatal(err)
		}
	}
	runs, err := listRuns(ctx, db)
	if err != nil || len(runs) != 1 || runs[0] != overNewYear {
		t.Fatalf("setting a run again replaces it: %v, %v", runs, err)
	}
	// The schema refuses a day that is not one.
	if err := setRun(ctx, db, run{Kind: byDates, Theme: "spring", FromMonth: 13, FromDay: 1, ToMonth: 1, ToDay: 1}, db.Now()); err == nil {
		t.Fatal("month 13 was stored")
	}

	for _, theme := range []string{"christmas", "everyday"} {
		if err := showTheme(ctx, db, theme, db.Now()); err != nil {
			t.Fatal(err)
		}
		if shown, err := shownTheme(ctx, db); err != nil || shown != theme {
			t.Fatalf("shown: %q, %v, want %q", shown, err, theme)
		}
	}
	if err := showTheme(ctx, db, "", db.Now()); err != nil {
		t.Fatal(err)
	}
	if shown, err := shownTheme(ctx, db); err != nil || shown != "" {
		t.Fatalf("handed back to the dates: %q, %v", shown, err)
	}

	for range 2 {
		if err := deleteRun(ctx, db, "christmas"); err != nil {
			t.Fatal(err)
		}
	}
	if runs, err := listRuns(ctx, db); err != nil || len(runs) != 0 {
		t.Fatalf("after deleting: %v, %v", runs, err)
	}
}

// Custom themes: what is stored comes back the same, and the schema refuses
// a row the API would, even when the API is not asked.
func TestCustomQueries(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	ours := custom{Name: "Our Christmas", CopiedFrom: "christmas", Look: xmsLook}
	added, err := addCustom(ctx, db, &ours, db.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(added.Key, "custom-") || added.Name != ours.Name ||
		!slices.Equal(added.Look.Banner, berry) || added.Look.Greeting != "Merry Christmas" {
		t.Fatalf("added: %+v", added)
	}
	plain := custom{Key: added.Key, Name: "Plain", Look: evLook}
	if _, err := putCustom(ctx, db, &plain, db.Now()); err != nil {
		t.Fatal(err)
	}
	list, err := listCustom(ctx, db)
	if err != nil || len(list) != 1 || list[0].Look.Banner != nil || list[0].Look.Greeting != "" ||
		list[0].CopiedFrom != "christmas" || !slices.Equal(list[0].Look.Active, indigo) {
		t.Fatalf("after a change: %+v, %v", list, err)
	}
	if _, err := putCustom(ctx, db, &custom{Key: "custom-999", Name: "Gone", Look: evLook}, db.Now()); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("changing one that is not there: %v", err)
	}

	bad := func(edit func(*custom)) *custom {
		c := custom{Name: "Bad", CopiedFrom: "everyday", Look: evLook}
		c.Look.Primary = slices.Clone(ink)
		edit(&c)
		return &c
	}
	for _, c := range []struct {
		name string
		row  *custom
		want error
	}{
		{"the same name in other letters", bad(func(c *custom) { c.Name = "PLAIN" }), store.ErrConflict},
		{"a blank name", bad(func(c *custom) { c.Name = "" }), nil},
		{"an untrimmed name", bad(func(c *custom) { c.Name = " Bad" }), nil},
		{"a page color in capitals", bad(func(c *custom) { c.Look.Ground = "#FFFFFF" }), nil},
		{"nine shades", bad(func(c *custom) { c.Look.Primary = ink[:9] }), nil},
		{"a shade by name", bad(func(c *custom) { c.Look.Primary[3] = "red" }), nil},
		{"a banner with no greeting", bad(func(c *custom) { c.Look.Banner = berry }), nil},
		{"a decoration the wall cannot draw", bad(func(c *custom) { c.Look.Decoration = "snow" }), nil},
		{"copied from no key", bad(func(c *custom) { c.CopiedFrom = "Not A Key" }), nil},
		{"a newline in the name", bad(func(c *custom) { c.Name = "Two\nlines" }), nil},
		{"a bidi override in the name", bad(func(c *custom) { c.Name = "Ours\u202eevil" }), nil},
		{"a zero-width space in the name", bad(func(c *custom) { c.Name = "Ou\u200brs" }), nil},
		{"a newline in the greeting", bad(func(c *custom) { c.Look.Banner, c.Look.Greeting = berry, "Merry\nChristmas" }), nil},
		{"a bidi override in the greeting", bad(func(c *custom) { c.Look.Banner, c.Look.Greeting = berry, "Merry\u202eChristmas" }), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := addCustom(ctx, db, c.row, db.Now())
			if err == nil || (c.want != nil && !errors.Is(err, c.want)) {
				t.Errorf("stored or the wrong refusal: %v", err)
			}
		})
	}

	// The row each of those spoils is a good one.
	if _, err := addCustom(ctx, db, bad(func(*custom) {}), db.Now()); err != nil {
		t.Fatalf("the good row: %v", err)
	}
	if n, err := countCustom(ctx, db); err != nil || n != 2 {
		t.Fatalf("count: %d, %v", n, err)
	}
	if err := deleteCustom(ctx, db, added.Key); err != nil {
		t.Fatal(err)
	}
	if err := deleteCustom(ctx, db, added.Key); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("deleting it again: %v", err)
	}
}
