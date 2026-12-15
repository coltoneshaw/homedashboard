package themes

import (
	"testing"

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

	december := run{Theme: "christmas", FromMonth: 12, FromDay: 1, ToMonth: 12, ToDay: 26}
	overNewYear := run{Theme: "christmas", FromMonth: 12, FromDay: 1, ToMonth: 1, ToDay: 1}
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
	if err := setRun(ctx, db, run{Theme: "spring", FromMonth: 13, FromDay: 1, ToMonth: 1, ToDay: 1}, db.Now()); err == nil {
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
