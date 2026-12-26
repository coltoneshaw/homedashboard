package goals

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// goalColumnsInOrder are the columns a bad goal row is written with, and
// goalBase their values for a good one: three books a week for one person.
// Each case below changes only what it needs, so a row is refused for the
// rule it names and no other.
var goalColumnsInOrder = []string{
	"container_id", "title", "short_title", "why", "type_key", "shape", "direction", "aggregate", "counting",
	"steps_ordered", "unit_kind", "unit_label", "decimals", "step_milli", "frame", "start_on", "due_on", "period",
	"weekdays", "rhythm", "audience", "tracking", "is_catch_up", "closed_on", "outcome", "continues_goal_id",
	"continues_kind", "created_by_id",
}

var goalBase = map[string]string{
	"title": "'A goal'", "short_title": "''", "why": "''", "type_key": "'count'", "shape": "'total'",
	"direction": "'at_least'", "aggregate": "NULL", "counting": "'sum'", "steps_ordered": "false",
	"unit_kind": "'count'", "unit_label": "'books'", "decimals": "0", "step_milli": "1000", "frame": "'repeating'",
	"start_on": "'2027-01-04'", "due_on": "NULL", "period": "'week'", "weekdays": "NULL", "rhythm": "'week'",
	"audience": "'people'", "tracking": "'each'", "is_catch_up": "false", "closed_on": "NULL", "outcome": "NULL",
	"continues_goal_id": "NULL", "continues_kind": "NULL", "created_by_id": "NULL",
}

// The good rows of the other shapes, as changes to goalBase.
var (
	byDate     = map[string]string{"frame": "'by_date'", "period": "NULL", "due_on": "'2027-06-30'", "rhythm": "'month'"}
	aLevel     = merged(byDate, map[string]string{"shape": "'level'", "direction": "NULL", "counting": "NULL", "aggregate": "'latest'"})
	aList      = merged(byDate, map[string]string{"shape": "'steps'", "direction": "NULL", "counting": "NULL", "unit_kind": "'none'", "rhythm": "'each'"})
	aDay       = merged(byDate, map[string]string{"shape": "'date'", "direction": "NULL", "counting": "NULL", "unit_kind": "'none'", "rhythm": "NULL", "tracking": "'shared'"})
	catchingUp = map[string]string{"is_catch_up": "true"}
)

// merged is the maps laid over one another, the later winning.
func merged(changes ...map[string]string) map[string]string {
	out := map[string]string{}
	for _, c := range changes {
		maps.Copy(out, c)
	}
	return out
}

// goalSQL is an INSERT of goalBase with changes laid over it, in the
// container given. $1 is the time it is written.
func goalSQL(container int64, changes ...map[string]string) string {
	values := merged(append([]map[string]string{goalBase, {"container_id": fmt.Sprint(container)}}, changes...)...)
	row := make([]string, len(goalColumnsInOrder))
	for i, col := range goalColumnsInOrder {
		row[i] = values[col]
	}
	// The goal's series is made first, in the same container, as insertGoal does.
	return `WITH s AS (INSERT INTO goal_series (container_id) VALUES (` + values["container_id"] + `) RETURNING id)
		INSERT INTO goals (` + strings.Join(goalColumnsInOrder, ", ") + `, series_id, created_at, updated_at)
		SELECT ` + strings.Join(row, ", ") + `, s.id, $1, $1 FROM s`
}

// refusedFor fails unless err is the schema refusing a row for the named
// constraint (or, for a NOT NULL, the named column). A key's refusal must
// also be the store's sentinel for it.
func refusedFor(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("the schema took a row %s should refuse", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("refused for another reason than %s: %v", want, err)
	}
	switch {
	case strings.HasSuffix(want, "_fkey") && !errors.Is(err, store.ErrReferenced):
		t.Fatalf("a foreign key's refusal is store.ErrReferenced: %v", err)
	case strings.HasSuffix(want, "key") && !strings.HasSuffix(want, "_fkey") && !errors.Is(err, store.ErrConflict):
		t.Fatalf("a unique key's refusal is store.ErrConflict: %v", err)
	}
}

func TestGoalSchemaRefusesBadRows(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := db.Now()
	fam := aFamily(t, db)

	top := aContainer(t, db, named("Top"))
	second := aContainer(t, db, named("Second"), inside(top))
	third := aContainer(t, db, named("Third"), inside(second))
	fourth := aContainer(t, db, named("Fourth"), inside(third))
	count := aCount(t, db, placedIn(top), forEach(fam.fi))
	household := aHabit(t, db, placedIn(top))
	list := aChecklist(t, db, placedIn(top), forEach(fam.wren))
	otherList := aChecklist(t, db, placedIn(top), forEach(fam.wren))
	aCount(t, db, placedIn(top), forEach(fam.fi), with(func(g *goalRow) {
		g.ContinuesGoalID, g.ContinuesKind = &count.Goal.ID, "repeat"
	}))
	tick := logged(t, db, list.Tracks[0], fixtureDay, quantity.Scale, ticking(list.Steps[0]))

	for _, key := range []string{"'habit'", "'example.waterings'", "'c" + strings.Repeat("a", 30) + "'"} {
		if err := store.Exec(ctx, db, "good row", goalSQL(top.ID, map[string]string{"type_key": key}), at); err != nil {
			t.Fatalf("type key %s was refused: %v", key, err)
		}
	}
	for name, change := range map[string]map[string]string{
		"a level": aLevel, "a list": aList, "a day": aDay, "a goal by a date": byDate, "catch-up": catchingUp,
	} {
		if err := store.Exec(ctx, db, "good row", goalSQL(top.ID, change), at); err != nil {
			t.Fatalf("%s was refused: %v", name, err)
		}
	}

	refusals := []struct {
		name string
		want string
		sql  string
		args []any
	}{
		// goal_containers
		{"a container at depth 5", "goal_containers_depth_check", fmt.Sprintf(
			`INSERT INTO goal_containers (parent_container_id, depth, name, created_at, updated_at)
			 VALUES (%d, 5, 'Fifth', $1, $1)`, fourth.ID), nil},
		{
			"a top container whose depth is not 1", "goal_containers_top_check",
			`INSERT INTO goal_containers (depth, name, created_at, updated_at) VALUES (2, 'Floating', $1, $1)`, nil,
		},
		{"a container with a parent and depth 1", "goal_containers_top_check", fmt.Sprintf(
			`INSERT INTO goal_containers (parent_container_id, depth, name, created_at, updated_at)
			 VALUES (%d, 1, 'Sunk', $1, $1)`, top.ID), nil},
		{"a container that is its own parent", "goal_containers_not_own_parent_check", fmt.Sprintf(
			`UPDATE goal_containers SET parent_container_id = id, updated_at = $1 WHERE id = %d`, second.ID), nil},
		{
			"a container whose end is before its start", "goal_containers_dates_check",
			`INSERT INTO goal_containers (depth, name, start_on, end_on, created_at, updated_at)
			 VALUES (1, 'Backwards', '2027-02-01', '2027-01-31', $1, $1)`, nil,
		},
		{
			"a container with no name", "goal_containers_name_check",
			`INSERT INTO goal_containers (depth, name, created_at, updated_at) VALUES (1, '', $1, $1)`, nil,
		},
		{
			"a container note of 2001 characters", "goal_containers_note_check",
			`INSERT INTO goal_containers (depth, name, note, created_at, updated_at) VALUES (1, 'Wordy', repeat('a', 2001), $1, $1)`, nil,
		},
		{
			"a container in one that does not exist", "goal_containers_parent_container_id_fkey",
			`INSERT INTO goal_containers (parent_container_id, depth, name, created_at, updated_at) VALUES (999999, 2, 'Lost', $1, $1)`, nil,
		},

		// goals
		{"a goal with no container", `column "container_id"`, goalSQL(top.ID, map[string]string{"container_id": "NULL"}), nil},
		{"a goal in a container that does not exist", "goal_series_container_id_fkey", goalSQL(999999), nil},
		{"a goal with no title", "goals_title_check", goalSQL(top.ID, map[string]string{"title": "''"}), nil},
		{"a short title of 25 characters", "goals_short_title_check", goalSQL(top.ID, map[string]string{"short_title": "repeat('a', 25)"}), nil},
		{"a why of 301 characters", "goals_why_check", goalSQL(top.ID, map[string]string{"why": "repeat('a', 301)"}), nil},
		{"a shape outside the four", "goals_shape_check", goalSQL(top.ID, byDate, map[string]string{"shape": "'ladder'"}), nil},
		{"a direction outside the two", "goals_direction_check", goalSQL(top.ID, map[string]string{"direction": "'sideways'"}), nil},
		{"an aggregate outside the two", "goals_aggregate_check", goalSQL(top.ID, aLevel, map[string]string{"aggregate": "'mean'"}), nil},
		{"a counting outside the two", "goals_counting_check", goalSQL(top.ID, map[string]string{"counting": "'hours'"}), nil},
		{"a unit kind outside the list", "goals_unit_kind_check", goalSQL(top.ID, map[string]string{"unit_kind": "'furlongs'"}), nil},
		{"a unit label of 17 characters", "goals_unit_label_check", goalSQL(top.ID, map[string]string{"unit_label": "repeat('a', 17)"}), nil},
		{"three decimal places", "goals_decimals_check", goalSQL(top.ID, map[string]string{"decimals": "3"}), nil},
		{"a step of nothing", "goals_step_milli_check", goalSQL(top.ID, map[string]string{"step_milli": "0"}), nil},
		{"a frame outside the four", "goals_frame_check", goalSQL(top.ID, map[string]string{"frame": "'decade'"}), nil},
		{"a period outside its list", "goals_period_check", goalSQL(top.ID, map[string]string{"period": "'fortnight'"}), nil},
		{"a rhythm outside its list", "goals_rhythm_check", goalSQL(top.ID, map[string]string{"rhythm": "'decade'"}), nil},
		{"a weekday mask of 128", "goals_weekdays_check", goalSQL(top.ID, map[string]string{"weekdays": "128", "rhythm": "'each'"}), nil},
		{"an audience outside the two", "goals_audience_check", goalSQL(top.ID, map[string]string{"audience": "'pets'"}), nil},
		{"a tracking outside the two", "goals_tracking_check", goalSQL(top.ID, map[string]string{"tracking": "'both'"}), nil},
		{"an outcome outside the four", "goals_outcome_check", goalSQL(top.ID, map[string]string{"closed_on": "'2027-02-01'", "outcome": "'won'"}), nil},
		{"a continuation of a third kind", "goals_continues_kind_check", goalSQL(top.ID, map[string]string{
			"continues_goal_id": fmt.Sprint(household.Goal.ID), "continues_kind": "'fork'",
		}), nil},
		{"a maker who does not exist", "goals_created_by_id_fkey", goalSQL(top.ID, map[string]string{"created_by_id": "999999"}), nil},
		{"a rhythm longer than its period", "goals_rhythm_within_period_check", goalSQL(top.ID, map[string]string{"rhythm": "'month'"}), nil},
		{"whole on a repeating goal", "goals_whole_check", goalSQL(top.ID, map[string]string{"rhythm": "'whole'"}), nil},
		{"a total with no direction", "goals_total_direction_check", goalSQL(top.ID, map[string]string{"direction": "NULL"}), nil},
		{"a total with no counting", "goals_total_counting_check", goalSQL(top.ID, map[string]string{"counting": "NULL"}), nil},
		{"a level with no aggregate", "goals_level_aggregate_check", goalSQL(top.ID, aLevel, map[string]string{"aggregate": "NULL"}), nil},
		{"a total with an aggregate", "goals_level_aggregate_check", goalSQL(top.ID, map[string]string{"aggregate": "'latest'"}), nil},
		{"steps_ordered on a count", "goals_steps_ordered_check", goalSQL(top.ID, map[string]string{"steps_ordered": "true"}), nil},
		{"a unit on a checklist", "goals_unit_check", goalSQL(top.ID, aList, map[string]string{"unit_kind": "'count'"}), nil},
		{"no unit on a count", "goals_unit_check", goalSQL(top.ID, map[string]string{"unit_kind": "'none'"}), nil},
		{"a repeating level", "goals_repeats_total_check", goalSQL(top.ID, aLevel, map[string]string{
			"frame": "'repeating'", "period": "'week'", "due_on": "NULL", "rhythm": "'week'",
		}), nil},
		{"a date goal with a rhythm", "goals_date_rhythm_check", goalSQL(top.ID, aDay, map[string]string{"rhythm": "'week'"}), nil},
		{"a count with no rhythm", "goals_date_rhythm_check", goalSQL(top.ID, map[string]string{"rhythm": "NULL"}), nil},
		{"a goal by a date with no end date", "goals_due_check", goalSQL(top.ID, byDate, map[string]string{"due_on": "NULL"}), nil},
		{"a year frame whose end is not a 31 December", "goals_year_check", goalSQL(top.ID, byDate, map[string]string{
			"frame": "'year'", "due_on": "'2027-12-30'",
		}), nil},
		{"an open goal with an end date", "goals_open_check", goalSQL(top.ID, byDate, map[string]string{"frame": "'open'"}), nil},
		{"a date goal that is not by a date", "goals_date_frame_check", goalSQL(top.ID, aDay, map[string]string{
			"frame": "'open'", "due_on": "NULL",
		}), nil},
		{"a date goal tracked each", "goals_date_tracking_check", goalSQL(top.ID, aDay, map[string]string{"tracking": "'each'"}), nil},
		{"an end date before the start", "goals_dates_check", goalSQL(top.ID, byDate, map[string]string{
			"due_on": "'2027-01-03'", "rhythm": "'day'",
		}), nil},
		{"weekdays without a weekly period", "goals_week_weekdays_check", goalSQL(top.ID, map[string]string{
			"period": "'month'", "rhythm": "'month'", "weekdays": "1",
		}), nil},
		{"weekdays on a weekly goal not paced each", "goals_week_weekdays_check", goalSQL(top.ID, map[string]string{
			"period": "'week'", "rhythm": "'week'", "weekdays": "1",
		}), nil},
		{"a household goal tracked each", "goals_household_check", goalSQL(top.ID, map[string]string{"audience": "'household'"}), nil},
		{"catch-up on a goal that counts days", "goals_catch_up_check", goalSQL(top.ID, catchingUp, map[string]string{"counting": "'days'"}), nil},
		{"catch-up on a cap", "goals_catch_up_check", goalSQL(top.ID, catchingUp, map[string]string{"direction": "'at_most'"}), nil},
		{"catch-up on fixed weekdays", "goals_catch_up_check", goalSQL(top.ID, catchingUp, map[string]string{"weekdays": "5"}), nil},
		{"catch-up on a goal that does not repeat", "goals_catch_up_check", goalSQL(top.ID, catchingUp, byDate), nil},
		{"closed_on without an outcome", "goals_closed_outcome_check", goalSQL(top.ID, map[string]string{"closed_on": "'2027-02-01'"}), nil},
		{"an outcome without closed_on", "goals_closed_outcome_check", goalSQL(top.ID, map[string]string{"outcome": "'reached'"}), nil},
		{"a goal continuing another with no kind", "goals_continues_check", goalSQL(top.ID, map[string]string{
			"continues_goal_id": fmt.Sprint(household.Goal.ID),
		}), nil},
		{"a goal continuing itself", "goals_not_own_continuation_check", fmt.Sprintf(
			`UPDATE goals SET continues_goal_id = id, continues_kind = 'repeat', updated_at = $1 WHERE id = %d`, household.Goal.ID), nil},
		{"a second live goal continuing the same one", "goals_continued_once_key", goalSQL(top.ID, map[string]string{
			"continues_goal_id": fmt.Sprint(count.Goal.ID), "continues_kind": "'replacement'",
		}), nil},
		{"a type key with an upper-case letter", "goals_type_key_check", goalSQL(top.ID, map[string]string{"type_key": "'Count'"}), nil},
		{"a type key with two dots", "goals_type_key_check", goalSQL(top.ID, map[string]string{"type_key": "'example.plant.waterings'"}), nil},
		{"a type key with a leading digit", "goals_type_key_check", goalSQL(top.ID, map[string]string{"type_key": "'1count'"}), nil},
		{"a type key over length", "goals_type_key_check", goalSQL(top.ID, map[string]string{
			"type_key": "'c" + strings.Repeat("a", 31) + "'",
		}), nil},

		// goal_people
		{"a role outside the two", "goal_people_role_check", fmt.Sprintf(
			`INSERT INTO goal_people (goal_id, person_id, role, created_at, updated_at) VALUES (%d, %d, 'boss', $1, $1)`,
			count.Goal.ID, fam.jo.ID), nil},
		{"a person note of 121 characters", "goal_people_note_check", fmt.Sprintf(
			`INSERT INTO goal_people (goal_id, person_id, role, note, created_at, updated_at)
			 VALUES (%d, %d, 'support', repeat('a', 121), $1, $1)`, count.Goal.ID, fam.jo.ID), nil},
		{"a person on a goal twice", "goal_people_pkey", fmt.Sprintf(
			`INSERT INTO goal_people (goal_id, person_id, role, created_at, updated_at) VALUES (%d, %d, 'support', $1, $1)`,
			count.Goal.ID, fam.fi.ID), nil},
		{"a person who does not exist", "goal_people_person_id_fkey", fmt.Sprintf(
			`INSERT INTO goal_people (goal_id, person_id, role, created_at, updated_at) VALUES (%d, 999999, 'owner', $1, $1)`,
			count.Goal.ID), nil},

		// goal_tracks
		{"a track for someone not on the goal", "goal_tracks_person_fkey", fmt.Sprintf(
			`INSERT INTO goal_tracks (goal_id, person_id, created_at, updated_at) VALUES (%d, %d, $1, $1)`,
			count.Goal.ID, fam.wren.ID), nil},
		{"a second track for one person", "goal_tracks_goal_person_key", fmt.Sprintf(
			`INSERT INTO goal_tracks (goal_id, person_id, created_at, updated_at) VALUES (%d, %d, $1, $1)`,
			count.Goal.ID, fam.fi.ID), nil},
		{"a second track with no person", "goal_tracks_goal_person_key", fmt.Sprintf(
			`INSERT INTO goal_tracks (goal_id, created_at, updated_at) VALUES (%d, $1, $1)`, household.Goal.ID), nil},
		{"a track whose start equals its target", "goal_tracks_start_target_check", fmt.Sprintf(
			`INSERT INTO goal_tracks (goal_id, start_milli, target_milli, created_at, updated_at) VALUES (%d, 5000, 5000, $1, $1)`,
			count.Goal.ID), nil},

		// goal_steps
		{"a step dated to a week_of that is not a Monday", "goal_steps_week_of_check", fmt.Sprintf(
			`INSERT INTO goal_steps (goal_id, title, week_of, created_at, updated_at) VALUES (%d, 'Tuesday', '2027-01-05', $1, $1)`,
			list.Goal.ID), nil},
		{"a step with no title", "goal_steps_title_check", fmt.Sprintf(
			`INSERT INTO goal_steps (goal_id, title, created_at, updated_at) VALUES (%d, '', $1, $1)`, list.Goal.ID), nil},

		// goal_entries
		{
			"an entry on another goal's step", "goal_entries_step_fkey", `
			INSERT INTO goal_entries (goal_id, track_id, step_id, on_date, value_milli, created_at, updated_at)
			VALUES ($2, $3, $4, '2027-01-05', 1000, $1, $1)`,
			[]any{otherList.Goal.ID, otherList.Tracks[0].ID, list.Steps[1].ID},
		},
		{
			"an entry on another goal's track", "goal_entries_track_fkey", `
			INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, created_at, updated_at)
			VALUES ($2, $3, '2027-01-05', 1000, $1, $1)`,
			[]any{count.Goal.ID, household.Tracks[0].ID},
		},
		{
			"a step entry whose value is not 1000", "goal_entries_step_value_check", `
			INSERT INTO goal_entries (goal_id, track_id, step_id, on_date, value_milli, created_at, updated_at)
			VALUES ($2, $3, $4, '2027-01-05', 2000, $1, $1)`,
			[]any{list.Goal.ID, list.Tracks[0].ID, list.Steps[1].ID},
		},
		{
			"a second live entry on one step", "goal_entries_step_once_key", `
			INSERT INTO goal_entries (goal_id, track_id, step_id, on_date, value_milli, created_at, updated_at)
			VALUES ($2, $3, $4, '2027-01-06', 1000, $1, $1)`,
			[]any{list.Goal.ID, list.Tracks[0].ID, list.Steps[0].ID},
		},
		{
			"an entry with origin source and no source", "goal_entries_source_check", `
			INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, origin, created_at, updated_at)
			VALUES ($2, $3, '2027-01-05', 1000, 'source', $1, $1)`,
			[]any{count.Goal.ID, count.Tracks[0].ID},
		},
		{
			"a note of 201 characters", "goal_entries_note_check", `
			INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, note, created_at, updated_at)
			VALUES ($2, $3, '2027-01-05', 1000, repeat('a', 201), $1, $1)`,
			[]any{count.Goal.ID, count.Tracks[0].ID},
		},
		{
			"a detail that is not an object", "goal_entries_detail_check", `
			INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, detail, created_at, updated_at)
			VALUES ($2, $3, '2027-01-05', 1000, '[1, 2]', $1, $1)`,
			[]any{count.Goal.ID, count.Tracks[0].ID},
		},
		{
			"an entry for someone who does not exist", "goal_entries_person_id_fkey", `
			INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, person_id, created_at, updated_at)
			VALUES ($2, $3, '2027-01-05', 1000, 999999, $1, $1)`,
			[]any{count.Goal.ID, count.Tracks[0].ID},
		},
	}
	for _, tc := range refusals {
		t.Run(tc.name, func(t *testing.T) {
			refusedFor(t, store.Exec(ctx, db, "bad row", tc.sql, append([]any{at}, tc.args...)...), tc.want)
		})
	}

	// A voided tick no longer holds its step: the step can be ticked again.
	if err := store.Exec(ctx, db, "void tick", `UPDATE goal_entries SET voided_at = $1 WHERE id = $2`, at, tick.ID); err != nil {
		t.Fatal(err)
	}
	logged(t, db, list.Tracks[0], fixtureDay.AddDays(1), quantity.Scale, ticking(list.Steps[0]))
}

func TestDeletingAContainerThatHoldsSomethingIsRefused(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	holdsAContainer := aContainer(t, db, named("Holds a container"))
	aContainer(t, db, named("Inside"), inside(holdsAContainer))
	holdsAGoal := aContainer(t, db, named("Holds a goal"))
	aHabit(t, db, placedIn(holdsAGoal))
	empty := aContainer(t, db, named("Empty"))

	for _, c := range []containerRow{holdsAContainer, holdsAGoal} {
		if err := deleteContainer(ctx, db, c.ID); !errors.Is(err, store.ErrReferenced) {
			t.Errorf("deleting %q: %v, want store.ErrReferenced", c.Name, err)
		}
	}
	if err := deleteContainer(ctx, db, empty.ID); err != nil {
		t.Fatalf("deleting an empty container: %v", err)
	}
	if _, err := getContainer(ctx, db, empty.ID); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("the empty container is still there: %v", err)
	}
	if err := deleteContainer(ctx, db, empty.ID); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("deleting it again: %v, want store.ErrNotFound", err)
	}
}

// goalIDs is the ids of the goals, in the order given.
func goalIDs(goals []goalRow) []int64 {
	out := make([]int64, len(goals))
	for i, g := range goals {
		out[i] = g.ID
	}
	return out
}

func TestAGoalAcrossThreeYearsIsFoundByOverlap(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	// Closed on its end date: a goal still open past its end is overdue and
	// stays live, so it would be found for 2029 too (below).
	long := aMeasure(t, db, with(func(g *goalRow) {
		g.StartOn, g.DueOn = dates.New(2026, 3, 1), dates.New(2028, 10, 31)
	}), closedOn(dates.New(2028, 10, 31), "reached"))
	closedInJune := aHabit(t, db, startingOn(dates.New(2026, 1, 5)), closedOn(dates.New(2026, 6, 15), "dropped"))
	archived := aHabit(t, db, startingOn(dates.New(2026, 1, 5)), with(func(g *goalRow) {
		at := time.Date(2026, time.February, 1, 9, 0, 0, 0, time.UTC)
		g.ArchivedAt = &at
	}))

	for _, tc := range []struct {
		from, to dates.Date
		want     []int64
	}{
		{dates.New(2025, 4, 1), dates.New(2025, 12, 31), nil},
		{dates.New(2026, 6, 1), dates.New(2026, 6, 30), []int64{long.Goal.ID, closedInJune.Goal.ID}},
		{dates.New(2026, 7, 1), dates.New(2026, 7, 31), []int64{long.Goal.ID}},
		{dates.New(2027, 2, 1), dates.New(2027, 3, 31), []int64{long.Goal.ID}},
		{dates.New(2028, 10, 31), dates.New(2028, 11, 30), []int64{long.Goal.ID}},
		{dates.New(2029, 1, 1), dates.New(2029, 6, 30), nil},
	} {
		got, err := listGoalsOverlapping(ctx, db, tc.from, tc.to)
		if err != nil {
			t.Fatal(err)
		}
		if ids := goalIDs(got); !slices.Equal(ids, tc.want) {
			t.Errorf("%s to %s: %v, want %v", tc.from, tc.to, ids, tc.want)
		}
	}
	if got, err := listGoalsOverlapping(ctx, db, dates.New(2020, 1, 1), dates.New(2030, 12, 31)); err != nil ||
		len(got) != 2 {
		t.Errorf("an archived goal (%d) is found for nothing: %v, %v", archived.Goal.ID, goalIDs(got), err)
	}

	overdue := aMeasure(t, db, with(func(g *goalRow) {
		g.StartOn, g.DueOn = dates.New(2026, 3, 1), dates.New(2028, 10, 31)
	}))
	got, err := listGoalsOverlapping(ctx, db, dates.New(2029, 1, 1), dates.New(2029, 6, 30))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(goalIDs(got), []int64{overdue.Goal.ID}) {
		t.Errorf("a goal left open past its end is still live: %v, want [%d]", goalIDs(got), overdue.Goal.ID)
	}
}

func TestLiveMeansStartedAndNotClosed(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	today := dates.New(2027, 3, 10)

	live := aHabit(t, db, startingOn(today.AddDays(-30)))
	startsToday := aHabit(t, db, startingOn(today))
	aHabit(t, db, startingOn(today.AddDays(1)))
	aHabit(t, db, startingOn(today.AddDays(-30)), closedOn(today.AddDays(-1), "reached"))
	aHabit(t, db, startingOn(today.AddDays(-30)), with(func(g *goalRow) {
		at := time.Date(2027, time.March, 1, 9, 0, 0, 0, time.UTC)
		g.ArchivedAt = &at
	}))

	got, err := listGoalsLive(ctx, db, today)
	if err != nil {
		t.Fatal(err)
	}
	if want := []int64{live.Goal.ID, startsToday.Goal.ID}; !slices.Equal(goalIDs(got), want) {
		t.Errorf("live on %s: %v, want %v", today, goalIDs(got), want)
	}
}

func TestValuesAreWholeThousandths(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	fam := aFamily(t, db)

	miles, err := quantity.Parse("3.2")
	if err != nil {
		t.Fatal(err)
	}
	run := aCount(t, db, forEach(fam.alex), target(miles), with(func(g *goalRow) {
		g.Title, g.UnitKind, g.UnitLabel, g.Decimals, g.StepMilli = "Run every week", "distance", "mi", 1, quantity.Scale/10
		g.Frame, g.DueOn, g.Period, g.Rhythm = "repeating", dates.Date{}, "week", "week"
	}))
	habit := aHabit(t, db, forEach(fam.fi))
	logged(t, db, habit.Tracks[0], fixtureDay, quantity.Scale)

	tracks, err := listTracks(ctx, db, []int64{run.Goal.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 || tracks[0].TargetMilli == nil || *tracks[0].TargetMilli != 3200 {
		t.Errorf("a target of 3.2 reads back as %+v, want 3200 thousandths", tracks)
	}
	if g, err := getGoal(ctx, db, run.Goal.ID); err != nil || g.StepMilli != 100 {
		t.Errorf("a step of 0.1 reads back as %d, %v, want 100", g.StepMilli, err)
	}
	entries, err := listLiveEntries(ctx, db, []int64{habit.Tracks[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].ValueMilli != 1000 {
		t.Errorf("one tick reads back as %+v, want 1000 thousandths", entries)
	}

	for _, row := range []any{containerRow{}, goalRow{}, goalPersonRow{}, trackRow{}, stepRow{}, entryRow{}} {
		typ := reflect.TypeOf(row)
		for i := range typ.NumField() {
			field := typ.Field(i)
			kind := field.Type.Kind()
			if kind == reflect.Pointer {
				kind = field.Type.Elem().Kind()
			}
			if kind == reflect.Float32 || kind == reflect.Float64 {
				t.Errorf("%s.%s is a float; a value is whole thousandths", typ.Name(), field.Name)
			}
		}
	}
}

// TestEveryQueryReadsBackWhatWasWritten reads each table back through its
// list queries: a goal's people, tracks, steps and entries, the goals by
// state, and the links the series walk follows.
func TestEveryQueryReadsBackWhatWasWritten(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	fam := aFamily(t, db)

	first := aCount(t, db, forEach(fam.fi, fam.wren), supportedBy(fam.jo), closedOn(dates.New(2027, 12, 31), "reached"))
	again := aCount(t, db, forEach(fam.fi, fam.wren), with(func(g *goalRow) {
		g.StartOn, g.DueOn = dates.New(2028, 1, 1), dates.New(2028, 12, 31)
		g.ContinuesGoalID, g.ContinuesKind = &first.Goal.ID, "repeat"
	}))
	gone := aMeasure(t, db, forEach(fam.alex), startsAt(quantity.Whole(90)), with(func(g *goalRow) {
		at := time.Date(2027, time.February, 1, 9, 0, 0, 0, time.UTC)
		g.ArchivedAt = &at
	}))
	list := aChecklist(t, db, sharedBy(fam.alex, fam.jo))
	trip := aCountdown(t, db)

	people, err := listGoalPeople(ctx, db, []int64{first.Goal.ID})
	if err != nil {
		t.Fatal(err)
	}
	roles := map[int64]string{}
	for _, p := range people {
		roles[p.PersonID] = p.Role
	}
	if want := map[int64]string{fam.fi.ID: "owner", fam.wren.ID: "owner", fam.jo.ID: "support"}; !reflect.DeepEqual(roles, want) {
		t.Errorf("people: %v, want %v", roles, want)
	}

	tracks, err := listTracks(ctx, db, []int64{first.Goal.ID, list.Goal.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 3 || *tracks[0].PersonID != fam.fi.ID || *tracks[1].PersonID != fam.wren.ID || tracks[2].PersonID != nil {
		t.Errorf("tracks: one each for the count, in order, then the list's shared one: %+v", tracks)
	}

	if noTracks, err := listTracks(ctx, db, []int64{trip.Goal.ID}); err != nil || len(noTracks) != 0 || len(trip.Tracks) != 0 {
		t.Errorf("a countdown has no track: %+v, %v", noTracks, err)
	}

	steps, err := listSteps(ctx, db, []int64{list.Goal.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 2 || steps[0].Title != "Pack the tent" || !steps[1].IsGate {
		t.Errorf("steps: %+v", steps)
	}

	shared := list.Tracks[0]
	older := logged(t, db, shared, fixtureDay, quantity.Scale, ticking(list.Steps[0]), doneBy(fam.alex))
	removed := logged(t, db, first.Tracks[0], fixtureDay.AddDays(1), quantity.Whole(2), voidedAt)
	newer := logged(t, db, first.Tracks[1], fixtureDay.AddDays(2), quantity.Whole(1), enteredBy(fam.jo))
	logged(t, db, first.Tracks[1], fixtureDay.AddDays(40), quantity.Whole(1))

	live, err := listLiveEntries(ctx, db, []int64{first.Tracks[0].ID, first.Tracks[1].ID, shared.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(live) != 3 {
		t.Errorf("live entries leave out the voided one: %+v", live)
	}
	inRange, err := listEntriesInRange(ctx, db, []int64{first.Goal.ID, list.Goal.ID}, fixtureDay, fixtureDay.AddDays(7))
	if err != nil {
		t.Fatal(err)
	}
	gotIDs := make([]int64, 0, len(inRange))
	for _, e := range inRange {
		gotIDs = append(gotIDs, e.ID)
	}
	if want := []int64{newer.ID, removed.ID, older.ID}; !slices.Equal(gotIDs, want) {
		t.Errorf("a range is newest first, voided included: %v, want %v", gotIDs, want)
	}
	if inRange[1].VoidedAt == nil || *inRange[0].RecordedByID != fam.jo.ID || *inRange[0].PersonID != fam.wren.ID ||
		*inRange[2].PersonID != fam.alex.ID || string(inRange[2].Detail) != "{}" || inRange[2].Origin != "hand" {
		t.Errorf("entries read back as written: %+v", inRange)
	}

	for state, want := range map[string][]int64{goalsClosed: {first.Goal.ID}, goalsArchived: {gone.Goal.ID}} {
		got, err := listGoalsByState(ctx, db, state)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(goalIDs(got), want) {
			t.Errorf("%s: %v, want %v", state, goalIDs(got), want)
		}
	}
	if _, err := listGoalsByState(ctx, db, "active"); err == nil {
		t.Error("listGoalsByState answers only closed and archived")
	}

	links, err := listGoalLinks(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 5 || links[1].ID != again.Goal.ID || *links[1].ContinuesGoalID != first.Goal.ID ||
		links[1].ContinuesKind != "repeat" || links[2].ArchivedAt == nil || links[0].ContinuesGoalID != nil {
		t.Errorf("links: %+v", links)
	}
	if g, err := getGoal(ctx, db, gone.Goal.ID); err != nil || g.Aggregate != "latest" || g.Direction != "" ||
		g.Period != "" || g.Weekdays != 0 || !g.ClosedOn.IsZero() {
		t.Errorf("a level's empty columns read back empty: %+v, %v", g, err)
	}
	if _, err := getGoal(ctx, db, 999999); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a goal that does not exist: %v", err)
	}
}

// deleteContainer removes a container, for the test of what the schema
// refuses: store.ErrReferenced while it holds a container or a goal,
// store.ErrNotFound when there is no such container.
func deleteContainer(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("delete goal container %d", id),
		`DELETE FROM goal_containers WHERE id = $1`, id)
}
