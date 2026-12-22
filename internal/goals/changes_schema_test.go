package goals

import (
	"fmt"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// TestGoalChangesRefuseBadRows is one refusal per CHECK of 00030's three
// tables, plus the good row each is a change away from.
func TestGoalChangesRefuseBadRows(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := db.Now()
	fam := aFamily(t, db)
	count := aCount(t, db, forEach(fam.finn))
	other := aCount(t, db, forEach(fam.wren))
	entry := logged(t, db, count.Tracks[0], fixtureDay, quantity.Scale)

	revision := func(cols, vals string) string {
		return `INSERT INTO goal_revisions (goal_id, track_id, effective_on, reason, created_at, ` + cols + `)
			VALUES ($2, $3, '2027-02-01', 'Changed', $1, ` + vals + `)`
	}
	edit := func(action, cols, vals string) string {
		return `INSERT INTO goal_entry_edits (entry_id, action, created_at, ` + cols + `)
			VALUES ($2, '` + action + `', $1, ` + vals + `)`
	}
	allEight := `old_on_date, new_on_date, old_value_milli, new_value_milli, old_note, new_note, old_detail, new_detail`
	eightValues := `'2027-01-04', '2027-01-05', 1000, 2000, '', 'a', '{}', '{}'`
	goalArgs := []any{count.Goal.ID, count.Tracks[0].ID}

	good := []struct {
		name, sql string
		args      []any
	}{
		{"a target revision", revision(`field, old_milli, new_milli`, `'target_milli', 5000, 8000`), goalArgs},
		{"a weekdays revision", revision(`field, old_mask, new_mask`, `'weekdays', 1, 127`), goalArgs},
		{"a due date revision", revision(`field, old_date, new_date`, `'due_on', '2027-06-01', NULL`), goalArgs},
		{"a catch-up revision", revision(`field, old_text, new_text`, `'is_catch_up', 'off', 'on'`), goalArgs},
		{"a period revision from none", revision(`field, old_text, new_text`, `'period', NULL, 'week'`), goalArgs},
		{"a type revision to an offered key", revision(`field, old_text, new_text`, `'type_key', 'count', 'example.pages'`), goalArgs},
		{"a skip", `INSERT INTO goal_skips (goal_id, person_id, from_on, to_on, kind, reason, created_by_id, created_at)
			VALUES ($2, $3, '2027-01-04', '2027-01-10', 'skip', 'Camp', $3, $1)`, []any{count.Goal.ID, fam.alex.ID}},
		{"time away for the household", `INSERT INTO goal_skips (from_on, to_on, kind, created_at)
			VALUES ('2027-01-04', '2027-01-10', 'away', $1)`, nil},
		{"a pause", `INSERT INTO goal_skips (goal_id, from_on, to_on, kind, created_at)
			VALUES ($2, '2027-01-04', '2027-01-10', 'paused', $1)`, []any{count.Goal.ID}},
		{"an edit with all eight columns", edit("edit", allEight, eightValues), []any{entry.ID}},
		{"a removal", edit("remove", `changed_by_id`, fmt.Sprint(fam.alex.ID)), []any{entry.ID}},
		{"a supersede", edit("supersede", `changed_by_id`, `NULL`), []any{entry.ID}},
	}
	for _, tc := range good {
		args := append([]any{at}, tc.args...)
		if err := store.Exec(ctx, db, tc.name, tc.sql, args...); err != nil {
			t.Fatalf("%s was refused: %v", tc.name, err)
		}
	}

	refusals := []struct {
		name, want, sql string
		args            []any
	}{
		// goal_revisions
		{"a field that is not listed", "goal_revisions_field_check", revision(`field`, `'title'`), goalArgs},
		{"a weekdays revision with an amount", "goal_revisions_milli_check", revision(`field, old_milli`, `'weekdays', 1000`), goalArgs},
		{"a target revision with a mask", "goal_revisions_mask_check", revision(`field, new_milli, new_mask`, `'target_milli', 1000, 3`), goalArgs},
		{"a target revision with a date", "goal_revisions_date_check", revision(`field, old_milli, new_date`, `'target_milli', 1000, '2027-01-01'`), goalArgs},
		{"a target revision with text", "goal_revisions_text_check", revision(`field, old_milli, new_text`, `'target_milli', 1000, 'x'`), goalArgs},
		{"a due date revision with text", "goal_revisions_text_check", revision(`field, old_text`, `'due_on', 'week'`), goalArgs},
		{"a mask of 0", "goal_revisions_old_mask_check", revision(`field, old_mask`, `'weekdays', 0`), goalArgs},
		{"a mask of 128", "goal_revisions_new_mask_check", revision(`field, new_mask`, `'weekdays', 128`), goalArgs},
		{
			"a container revision with one container", "goal_revisions_container_check",
			revision(`field, old_container_id`, `'container_id', `+fmt.Sprint(count.Goal.ContainerID)), goalArgs,
		},
		{
			"a target revision naming a container", "goal_revisions_container_check",
			revision(`field, old_container_id, new_container_id`, `'target_milli', `+fmt.Sprint(count.Goal.ContainerID)+`, `+fmt.Sprint(count.Goal.ContainerID)), goalArgs,
		},
		{"a rhythm that is not a rhythm", "goal_revisions_rhythm_check", revision(`field, old_text, new_text`, `'rhythm', 'week', 'fortnight'`), goalArgs},
		{"a rhythm revision with no old word", "goal_revisions_rhythm_check", revision(`field, new_text`, `'rhythm', 'week'`), goalArgs},
		{"a period that is not a period", "goal_revisions_period_check", revision(`field, old_text, new_text`, `'period', 'week', 'quarter'`), goalArgs},
		{"a frame that is not a frame", "goal_revisions_frame_check", revision(`field, old_text, new_text`, `'frame', 'open', 'forever'`), goalArgs},
		{"a catch-up revision that is not on or off", "goal_revisions_catch_up_check", revision(`field, old_text, new_text`, `'is_catch_up', 'off', 'yes'`), goalArgs},
		{"a tracking revision that is not a tracking", "goal_revisions_tracking_check", revision(`field, old_text, new_text`, `'tracking', 'each', 'both'`), goalArgs},
		{"a type key that is not a key", "goal_revisions_type_key_check", revision(`field, old_text, new_text`, `'type_key', 'count', 'Not A Key'`), goalArgs},
		{"a text of 65 characters", "goal_revisions_new_text_check", revision(`field, old_text, new_text`, `'type_key', 'count', repeat('a', 65)`), goalArgs},
		{"no reason", "goal_revisions_reason_check", `INSERT INTO goal_revisions (goal_id, field, effective_on, reason, created_at)
			VALUES ($2, 'start_on', '2027-02-01', '', $1)`, []any{count.Goal.ID}},
		{"a reason of 301 characters", "goal_revisions_reason_check", `INSERT INTO goal_revisions (goal_id, field, effective_on, reason, created_at)
			VALUES ($2, 'start_on', '2027-02-01', repeat('a', 301), $1)`, []any{count.Goal.ID}},
		{"a track of another goal", "goal_revisions_track_fkey", revision(`field`, `'target_milli'`), []any{count.Goal.ID, other.Tracks[0].ID}},
		{"a goal that does not exist", "goal_revisions_goal_id_fkey", `INSERT INTO goal_revisions (goal_id, field, effective_on, reason, created_at)
			VALUES (999999, 'start_on', '2027-02-01', 'Changed', $1)`, nil},

		// goal_skips
		{"a skip that ends before it starts", "goal_skips_range_check", `INSERT INTO goal_skips (goal_id, from_on, to_on, kind, created_at)
			VALUES ($2, '2027-01-10', '2027-01-09', 'skip', $1)`, []any{count.Goal.ID}},
		{"a skip with no goal", "goal_skips_skip_goal_check", `INSERT INTO goal_skips (from_on, to_on, kind, created_at)
			VALUES ('2027-01-04', '2027-01-10', 'skip', $1)`, nil},
		{"time away with a goal", "goal_skips_away_goal_check", `INSERT INTO goal_skips (goal_id, from_on, to_on, kind, created_at)
			VALUES ($2, '2027-01-04', '2027-01-10', 'away', $1)`, []any{count.Goal.ID}},
		{"a pause with no goal", "goal_skips_paused_check", `INSERT INTO goal_skips (from_on, to_on, kind, created_at)
			VALUES ('2027-01-04', '2027-01-10', 'paused', $1)`, nil},
		{"a pause made by a person", "goal_skips_paused_check", `INSERT INTO goal_skips (goal_id, from_on, to_on, kind, created_by_id, created_at)
			VALUES ($2, '2027-01-04', '2027-01-10', 'paused', $3, $1)`, []any{count.Goal.ID, fam.alex.ID}},
		{"a kind that is not a kind", "goal_skips_kind_check", `INSERT INTO goal_skips (goal_id, from_on, to_on, kind, created_at)
			VALUES ($2, '2027-01-04', '2027-01-10', 'excuse', $1)`, []any{count.Goal.ID}},
		{"a reason of 81 characters", "goal_skips_reason_check", `INSERT INTO goal_skips (goal_id, from_on, to_on, reason, created_at)
			VALUES ($2, '2027-01-04', '2027-01-10', repeat('a', 81), $1)`, []any{count.Goal.ID}},

		// goal_entry_edits
		{"an action that is not an action", "goal_entry_edits_action_check", edit("rename", ``+`changed_by_id`, `NULL`), []any{entry.ID}},
		{"a removal with an old day", "goal_entry_edits_shape_check", edit("remove", `old_on_date`, `'2027-01-04'`), []any{entry.ID}},
		{"a removal with a new detail", "goal_entry_edits_shape_check", edit("remove", `new_detail`, `'{}'`), []any{entry.ID}},
		{"a restore with a value", "goal_entry_edits_shape_check", edit("restore", `new_value_milli`, `1000`), []any{entry.ID}},
		{
			"an edit with no new note", "goal_entry_edits_shape_check",
			edit("edit", `old_on_date, new_on_date, old_value_milli, new_value_milli, old_note, old_detail, new_detail`,
				`'2027-01-04', '2027-01-05', 1000, 2000, '', '{}', '{}'`),
			[]any{entry.ID},
		},
		{"an edit with nothing in it", "goal_entry_edits_shape_check", edit("edit", `changed_by_id`, `NULL`), []any{entry.ID}},
		{
			"a note of 201 characters", "goal_entry_edits_new_note_check",
			edit("edit", allEight, `'2027-01-04', '2027-01-05', 1000, 2000, '', repeat('a', 201), '{}', '{}'`),
			[]any{entry.ID},
		},
		{
			"a detail that is not an object", "goal_entry_edits_old_detail_check",
			edit("edit", allEight, `'2027-01-04', '2027-01-05', 1000, 2000, '', '', '[1]', '{}'`),
			[]any{entry.ID},
		},
		{"an edit of an entry that does not exist", "goal_entry_edits_entry_id_fkey", edit("remove", `changed_by_id`, `NULL`), []any{int64(999999)}},
	}
	for _, tc := range refusals {
		t.Run(tc.name, func(t *testing.T) {
			refusedFor(t, store.Exec(ctx, db, "bad row", tc.sql, append([]any{at}, tc.args...)...), tc.want)
		})
	}
}

// The three rules below are Rhonda's finding on #24: rules that compared two
// rows were held by the code that writes them. Each now refuses the row
// itself, written however it is written.

// Invariant 3: a container's depth is its parent's plus one.
func TestAContainerIsOneDeeperThanItsParent(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := db.Now()

	top := aContainer(t, db, named("Top"))
	second := aContainer(t, db, named("Second"), inside(top))
	insert := `INSERT INTO goal_containers (parent_container_id, depth, name, created_at, updated_at)
		VALUES ($2, $3, 'Made by hand', $1, $1)`
	for name, tc := range map[string]struct {
		parent int64
		depth  int
	}{
		"two below a top container":  {top.ID, 3},
		"level with its parent":      {second.ID, 2},
		"a top container's sibling":  {top.ID, 1},
		"one above the parent":       {second.ID, 1},
		"a depth of 4 under a 2":     {second.ID, 4},
		"deep, under the wrong tier": {top.ID, 4},
	} {
		err := store.Exec(ctx, db, name, insert, at, tc.parent, tc.depth)
		if err == nil {
			t.Errorf("%s: the schema took a container of the wrong depth", name)
		}
	}
	refusedFor(t, store.Exec(ctx, db, "wrong depth", insert, at, top.ID, 3), "goal_containers_parent_depth_fkey")
	if err := store.Exec(ctx, db, "right depth", insert, at, second.ID, 3); err != nil {
		t.Fatalf("a container one deeper than its parent was refused: %v", err)
	}

	// A move that leaves the container and what is under it where they
	// were, one statement, is refused; one that renumbers them is not.
	move := aContainer(t, db, named("Mover"), inside(top))
	child := aContainer(t, db, named("Mover's child"), inside(move))
	refusedFor(t, store.Exec(ctx, db, "move alone", `UPDATE goal_containers SET parent_container_id = $1 WHERE id = $2`,
		second.ID, move.ID), "goal_containers_parent_depth_fkey")
	refusedFor(t, store.Exec(ctx, db, "move and renumber the container only",
		`UPDATE goal_containers SET parent_container_id = $1, depth = 3 WHERE id = $2`, second.ID, move.ID),
		"goal_containers_parent_depth_fkey")
	if err := store.Exec(ctx, db, "move and renumber", `
		UPDATE goal_containers SET parent_container_id = CASE WHEN id = $2 THEN $1::bigint ELSE parent_container_id END,
			depth = depth + 1 WHERE id IN ($2, $3)`, second.ID, move.ID, child.ID); err != nil {
		t.Fatalf("moving a container with what is under it was refused: %v", err)
	}
}

// Invariant 2: a live track's person matches the goal's tracking and audience.
func TestALiveTracksPersonMatchesTheGoalsTracking(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := db.Now()
	fam := aFamily(t, db)

	each := aCount(t, db, forEach(fam.finn), supportedBy(fam.jo))
	shared := aCount(t, db, sharedBy(fam.finn, fam.wren))
	household := aHabit(t, db)
	addPerson := `INSERT INTO goal_people (goal_id, person_id, role, created_at, updated_at) VALUES ($2, $3, $4, $1, $1)`
	addTrack := `INSERT INTO goal_tracks (goal_id, person_id, created_at, updated_at) VALUES ($2, $3, $1, $1)`
	addEnded := `INSERT INTO goal_tracks (goal_id, person_id, ended_on, created_at, updated_at) VALUES ($2, $3, '2027-01-10', $1, $1)`

	// A shared or household goal has one number and no person on it.
	if err := store.Exec(ctx, db, "end the shared track", `UPDATE goal_tracks SET ended_on = '2027-01-10' WHERE goal_id = $1`, shared.Goal.ID); err != nil {
		t.Fatal(err)
	}
	refusedFor(t, store.Exec(ctx, db, "a person's live track on a shared goal", addTrack, at, shared.Goal.ID, fam.finn.ID),
		"goal_tracks_tracking_check")
	if err := store.Exec(ctx, db, "a person's ended track on a shared goal", addEnded, at, shared.Goal.ID, fam.wren.ID); err != nil {
		t.Fatalf("a track a tracking change put away was refused: %v", err)
	}
	if err := store.Exec(ctx, db, "a household supporter", addPerson, at, household.Goal.ID, fam.jo.ID, "support"); err != nil {
		t.Fatal(err)
	}
	refusedFor(t, store.Exec(ctx, db, "a person's track on a household goal", addTrack, at, household.Goal.ID, fam.jo.ID),
		"goal_tracks_tracking_check")

	// An each goal has a person on every live track, and they own the goal.
	refusedFor(t, store.Exec(ctx, db, "a track with no person on an each goal",
		`INSERT INTO goal_tracks (goal_id, created_at, updated_at) VALUES ($2, $1, $1)`, at, each.Goal.ID),
		"goal_tracks_tracking_check")
	if err := store.Exec(ctx, db, "a supporter's track", addTrack, at, each.Goal.ID, fam.jo.ID); err == nil {
		t.Fatal("a supporter was given a live track")
	}
	refusedFor(t, store.Exec(ctx, db, "a supporter's track", addTrack, at, each.Goal.ID, fam.jo.ID), "goal_tracks_owner_check")
	if err := store.Exec(ctx, db, "a supporter's ended track", addEnded, at, each.Goal.ID, fam.jo.ID); err != nil {
		t.Fatalf("an ended track of a supporter was refused: %v", err)
	}
	refusedFor(t, store.Exec(ctx, db, "an owner who left, still holding a live track",
		`UPDATE goal_people SET left_on = '2027-01-10' WHERE goal_id = $1 AND person_id = $2`, each.Goal.ID, fam.finn.ID),
		"goal_tracks_owner_check")
	refusedFor(t, store.Exec(ctx, db, "an owner made a supporter, still holding a live track",
		`UPDATE goal_people SET role = 'support' WHERE goal_id = $1 AND person_id = $2`, each.Goal.ID, fam.finn.ID),
		"goal_tracks_owner_check")

	// A change of tracking is judged when it ends, not statement by statement.
	refusedFor(t, store.Exec(ctx, db, "tracking changed and the tracks left",
		`UPDATE goals SET tracking = 'shared' WHERE id = $1`, each.Goal.ID), "goal_tracks_tracking_check")
	err := db.InTx(ctx, func(tx store.Tx) error {
		if err := store.Exec(ctx, tx, "change tracking", `UPDATE goals SET tracking = 'shared' WHERE id = $1`, each.Goal.ID); err != nil {
			return err
		}
		if err := store.Exec(ctx, tx, "end the track", `UPDATE goal_tracks SET ended_on = '2027-01-10' WHERE goal_id = $1 AND person_id IS NOT NULL`, each.Goal.ID); err != nil {
			return err
		}
		return store.Exec(ctx, tx, "add the shared track",
			`INSERT INTO goal_tracks (goal_id, created_at, updated_at) VALUES ($2, $1, $1)`, at, each.Goal.ID)
	})
	if err != nil {
		t.Fatalf("a whole tracking change was refused: %v", err)
	}
}

// Invariant 1: an entry's person matches its track's, and is nobody's on a household goal.
func TestAnEntrysPersonMatchesItsTracks(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := db.Now()
	fam := aFamily(t, db)

	each := aCount(t, db, forEach(fam.finn, fam.wren))
	shared := aCount(t, db, sharedBy(fam.finn, fam.wren))
	household := aHabit(t, db)
	add := `INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, person_id, created_at, updated_at)
		VALUES ($2, $3, '2027-01-05', 1000, $4, $1, $1)`
	var none *int64

	refusedFor(t, store.Exec(ctx, db, "a person on a household entry", add, at, household.Goal.ID, household.Tracks[0].ID, fam.alex.ID),
		"goal_entries_household_person_check")
	if err := store.Exec(ctx, db, "nobody on a household entry", add, at, household.Goal.ID, household.Tracks[0].ID, none); err != nil {
		t.Fatalf("a household entry with nobody was refused: %v", err)
	}
	refusedFor(t, store.Exec(ctx, db, "another person on a person's track", add, at, each.Goal.ID, each.Tracks[0].ID, fam.wren.ID),
		"goal_entries_track_person_check")
	refusedFor(t, store.Exec(ctx, db, "nobody on a person's track", add, at, each.Goal.ID, each.Tracks[0].ID, none),
		"goal_entries_track_person_check")
	if err := store.Exec(ctx, db, "the track's person", add, at, each.Goal.ID, each.Tracks[0].ID, fam.finn.ID); err != nil {
		t.Fatalf("an entry for the track's person was refused: %v", err)
	}
	refusedFor(t, store.Exec(ctx, db, "someone not on a shared goal", add, at, shared.Goal.ID, shared.Tracks[0].ID, fam.alex.ID),
		"goal_entries_person_on_goal_check")
	if err := store.Exec(ctx, db, "an owner on a shared track", add, at, shared.Goal.ID, shared.Tracks[0].ID, fam.wren.ID); err != nil {
		t.Fatalf("an entry for an owner of a shared goal was refused: %v", err)
	}

	// Moving an entry to another person's track needs its person to move too.
	e := logged(t, db, each.Tracks[0], fixtureDay, quantity.Scale)
	refusedFor(t, store.Exec(ctx, db, "move an entry's track alone",
		`UPDATE goal_entries SET track_id = $1 WHERE id = $2`, each.Tracks[1].ID, e.ID), "goal_entries_track_person_check")
	refusedFor(t, store.Exec(ctx, db, "change an entry's person alone",
		`UPDATE goal_entries SET person_id = $1 WHERE id = $2`, fam.wren.ID, e.ID), "goal_entries_track_person_check")
	if err := store.Exec(ctx, db, "move an entry and its person",
		`UPDATE goal_entries SET track_id = $1, person_id = $2 WHERE id = $3`, each.Tracks[1].ID, fam.wren.ID, e.ID); err != nil {
		t.Fatalf("moving an entry with its person was refused: %v", err)
	}
}
