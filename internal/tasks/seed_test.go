package tasks_test

import (
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/tasks"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// After a seed the sample family has its plain to-dos on GET /todos, each
// with the right person, due day and tick, and the made-by names on the
// tasks themselves. A second seed adds nothing.
func TestSeedGivesTheSampleFamilyTheirToDos(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	today := dates.Of(apitest.Now.In(time.UTC))
	senv := &seed.Env{DB: w.env.DB, Clock: w.env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
	for range 2 {
		if err := new(tasks.Service).Seed(t.Context(), senv); err != nil {
			t.Fatal(err)
		}
	}

	people := map[string]int64{"Alex": w.alex, "Jo": w.jo, "Fi": w.fi, "Wren": w.wren}
	want := []struct {
		title, who, due string
		done            bool
	}{
		{"Call the dentist", "Alex", "later", false},
		{"Return library books", "Alex", "late", false},
		{"Pack the swim bag", "Jo", "today", false},
		{"Practice the spelling words", "Fi", "today", false},
		{"Water the plants", "Fi", "today", true},
		{"Find the blue scarf", "Wren", "later", false},
		{"Pick a book for bedtime", "Wren", "today", false},
	}
	got := w.todos(t, w.parent, "")
	if len(got) != len(want) {
		t.Fatalf("got %d to-dos after seeding twice, want %d: %+v", len(got), len(want), got)
	}
	byTitle := map[string]wire.Todo{}
	for _, g := range got {
		byTitle[g.Title] = g
	}
	for _, x := range want {
		g, ok := byTitle[x.title]
		switch {
		case !ok:
			t.Errorf("no to-do %q", x.title)
		case g.PersonID != people[x.who]:
			t.Errorf("%q is %d's, want %s (%d)", x.title, g.PersonID, x.who, people[x.who])
		case g.Due != x.due || g.Done != x.done || g.Source != "task":
			t.Errorf("%q = %+v, want due %s, done %v", x.title, g, x.due, x.done)
		}
	}

	madeBy := map[string]int64{}
	for _, task := range w.listed(t, w.parent) {
		if task.CreatedBy != nil {
			madeBy[task.Title] = *task.CreatedBy
		}
	}
	for title, who := range map[string]int64{
		"Practice the spelling words": w.alex,
		"Find the blue scarf":         w.wren,
	} {
		if madeBy[title] != who {
			t.Errorf("%q made by %d, want %d", title, madeBy[title], who)
		}
	}
}
