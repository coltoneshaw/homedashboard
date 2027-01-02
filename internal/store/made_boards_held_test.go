package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("128_made_boards_held", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		b := heldBoard(ctx, t, db, "held", "Held")
		at := db.Now()
		if err := db.InTx(ctx, func(tx store.Tx) error {
			return store.MadeBoardArchiveTx(ctx, tx, "projects", b.Key, &at)
		}); err != nil {
			t.Fatal(err)
		}
	})
	registerRoundTrip("129_projects", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		b := heldBoard(ctx, t, db, "project-round-trip", "Round trip project")
		l := newList(ctx, t, db, false)
		extra := newList(ctx, t, db, false)
		foundationExec(ctx, t, db, `INSERT INTO project_templates (key, name, blurb, day_means, has_dinner) VALUES ('trip', 'A trip', '', 'on', false)`)
		foundationExec(ctx, t, db, `INSERT INTO project_template_lists (template_id, sort_order, is_tasks, name)
			SELECT id, 0, true, NULL FROM project_templates WHERE key = 'trip'
			UNION ALL SELECT id, 1, false, 'Packing' FROM project_templates WHERE key = 'trip'`)
		foundationExec(ctx, t, db, `INSERT INTO project_template_rows (template_id, list_id, title, note, days_before, sort_order)
			SELECT template_id, id, CASE WHEN is_tasks THEN 'Book' ELSE 'Clothes' END, '', 2, 0 FROM project_template_lists`)
		foundationExec(ctx, t, db, `INSERT INTO projects (name, day, start_time, end_time, template_id, board_key, is_for_everyone, created_at)
			SELECT 'Away', '2026-12-20', '09:00', '11:00', id, $1, true, $2 FROM project_templates WHERE key = 'trip'`, b.Key, foundationAt)
		foundationExec(ctx, t, db, `INSERT INTO project_lists (project_id, list_id, sort_order, is_tasks)
			SELECT id, $1::bigint, 0, true FROM projects UNION ALL SELECT id, $2::bigint, 1, false FROM projects`, l.ID, extra.ID)
		foundationExec(ctx, t, db, `INSERT INTO project_people (project_id, person_id) SELECT p.id, pe.id FROM projects p, people pe LIMIT 1`)
	})
	// 00138_project_goals.sql: named 99 so that it runs after 34_goals and
	// 129_projects, whose rows it needs: seeders run in order of name.
	registerRoundTrip("99_project_goals", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `INSERT INTO project_goals (project_id, series_id, added_at)
			SELECT p.id, s.id, $1 FROM projects p, goal_series s LIMIT 1`, foundationAt)
	})
	// 00147_project_guests.sql: after 129_projects and the contacts, whose
	// rows it needs.
	registerRoundTrip("99_project_guests", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `INSERT INTO project_guests (project_id, contact_id, added_at)
			SELECT p.id, c.id, $1 FROM projects p, contacts c LIMIT 1`, foundationAt)
	})
	// project_money: after 129_projects, whose rows it needs. The ref names a
	// budget category by its outside id and is never a foreign key.
	registerRoundTrip("99_project_money", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `INSERT INTO project_money (project_id, category_ref, added_at)
			SELECT id, 'c-groceries', $1 FROM projects LIMIT 1`, foundationAt)
	})
}

func heldBoard(ctx context.Context, t *testing.T, db *store.DB, key, name string) store.MadeBoard {
	t.Helper()
	var b store.MadeBoard
	if err := db.InTx(ctx, func(tx store.Tx) error {
		var err error
		b, err = store.MadeBoardCreateHeldTx(ctx, tx, &store.HeldBoard{
			Module: "projects", KeyBase: key, Name: name,
			Thing: func(k string) string { return "board." + k }, Everyone: true,
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestHeldBoards(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db := storetest.Open(t)
	if _, err := db.MadeBoardCreate(ctx, "trip", "Trip", 0, "board.trip", true); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, key, board, wantKey, wantName string
	}{
		{"a free key and name stay as asked", "beach", "Beach", "beach", "Beach"},
		{"a taken key and name get a number", "trip", "TRIP", "trip-2", "TRIP 2"},
		{"and the next one the next number", "trip", "Trip", "trip-3", "Trip 3"},
	}
	for _, c := range cases {
		b := heldBoard(ctx, t, db, c.key, c.board)
		if b.Key != c.wantKey || b.Name != c.wantName || b.Module != "projects" {
			t.Errorf("%s: got %q %q %q, want %q %q projects", c.name, b.Key, b.Name, b.Module, c.wantKey, c.wantName)
		}
	}

	at := db.Now()
	steps := []struct {
		name, module, key string
		archive           bool
		want              error
	}{
		{name: "another module may not put it away", module: "chores", key: "beach", archive: true, want: store.ErrNotFound},
		{name: "a board no module holds is not put away", module: "projects", key: "trip", archive: true, want: store.ErrNotFound},
		{name: "its module puts it away", module: "projects", key: "beach", archive: true},
		{name: "and brings it back", module: "projects", key: "beach"},
	}
	for _, s := range steps {
		when := &at
		if !s.archive {
			when = nil
		}
		err := db.InTx(ctx, func(tx store.Tx) error { return store.MadeBoardArchiveTx(ctx, tx, s.module, s.key, when) })
		if !errors.Is(err, s.want) {
			t.Fatalf("%s: got %v, want %v", s.name, err, s.want)
		}
		if s.want != nil {
			continue
		}
		b, err := db.MadeBoardGet(ctx, s.key)
		if err != nil {
			t.Fatal(err)
		}
		if (b.ArchivedAt != nil) != s.archive {
			t.Errorf("%s: archived at %v", s.name, b.ArchivedAt)
		}
	}
}
