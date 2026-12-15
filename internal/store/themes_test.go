package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("07_themes", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		if err := db.ThemeRunSet(ctx, store.ThemeRun{Theme: "christmas", FromMonth: 12, FromDay: 1, ToMonth: 1, ToDay: 1}); err != nil {
			t.Errorf("set theme run: %v", err)
		}
		if err := db.ThemeShow(ctx, "christmas"); err != nil {
			t.Errorf("show theme: %v", err)
		}
	})
}

func TestThemes(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	if shown, err := db.ThemeShown(ctx); err != nil || shown != "" {
		t.Fatalf("nothing picked yet: %q, %v", shown, err)
	}
	if runs, err := db.ThemeRuns(ctx); err != nil || len(runs) != 0 {
		t.Fatalf("no runs yet: %v, %v", runs, err)
	}

	december := store.ThemeRun{Theme: "christmas", FromMonth: 12, FromDay: 1, ToMonth: 12, ToDay: 26}
	overNewYear := store.ThemeRun{Theme: "christmas", FromMonth: 12, FromDay: 1, ToMonth: 1, ToDay: 1}
	for _, run := range []store.ThemeRun{december, overNewYear} {
		if err := db.ThemeRunSet(ctx, run); err != nil {
			t.Fatal(err)
		}
	}
	runs, err := db.ThemeRuns(ctx)
	if err != nil || len(runs) != 1 || runs[0] != overNewYear {
		t.Fatalf("setting a run again replaces it: %v, %v", runs, err)
	}
	// The schema refuses a day that is not one.
	if err := db.ThemeRunSet(ctx, store.ThemeRun{Theme: "spring", FromMonth: 13, FromDay: 1, ToMonth: 1, ToDay: 1}); err == nil {
		t.Fatal("month 13 was stored")
	}

	for _, theme := range []string{"christmas", "everyday"} {
		if err := db.ThemeShow(ctx, theme); err != nil {
			t.Fatal(err)
		}
		if shown, err := db.ThemeShown(ctx); err != nil || shown != theme {
			t.Fatalf("shown: %q, %v, want %q", shown, err, theme)
		}
	}
	if err := db.ThemeShow(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if shown, err := db.ThemeShown(ctx); err != nil || shown != "" {
		t.Fatalf("handed back to the dates: %q, %v", shown, err)
	}

	for range 2 {
		if err := db.ThemeRunDelete(ctx, "christmas"); err != nil {
			t.Fatal(err)
		}
	}
	if runs, err := db.ThemeRuns(ctx); err != nil || len(runs) != 0 {
		t.Fatalf("after deleting: %v, %v", runs, err)
	}
}
