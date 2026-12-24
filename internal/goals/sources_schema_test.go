package goals

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func TestGoalSourceSchemaRefusesBadRows(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := db.Now()
	fam := aFamily(t, db)
	top := aContainer(t, db)
	fed := aHabit(t, db, placedIn(top))
	other := aHabit(t, db, placedIn(top))
	src, err := insertSource(ctx, db, sourceRow{
		GoalID: fed.Goal.ID, OfferKey: "plants.waterings", Module: "plants",
		Picked: []byte(`{"plant":["fern"]}`), ReadsFrom: fixtureDay,
	}, at)
	if err != nil {
		t.Fatal(err)
	}
	otherSrc, err := insertSource(ctx, db, sourceRow{
		GoalID: other.Goal.ID, OfferKey: "plants.waterings", Module: "plants",
		Picked: []byte(`{}`), ReadsFrom: fixtureDay,
	}, at)
	if err != nil {
		t.Fatal(err)
	}
	track := fed.Tracks[0].ID
	one, err := insertFedEntry(ctx, db, entryRow{
		GoalID: fed.Goal.ID, TrackID: track, OnDate: fixtureDay,
		ValueMilli: quantity.Scale, Detail: []byte(`{}`), SourceID: &src.ID, SourceRef: "fern:1",
	}, at)
	if err != nil {
		t.Fatal(err)
	}
	hand := logged(t, db, fed.Tracks[0], fixtureDay, quantity.Scale)
	if err := supersedeEntry(ctx, db, hand.ID, one.ID, at); err != nil {
		t.Fatalf("a hand entry superseded by a fed one was refused: %v", err)
	}
	live := logged(t, db, fed.Tracks[0], fixtureDay.AddDays(1), quantity.Scale)

	for _, tc := range []struct {
		name, want, sql string
		args            []any
	}{
		{"a second live source for a goal", "goal_sources_live_key", `
			INSERT INTO goal_sources (goal_id, offer_key, module, reads_from, created_at, updated_at)
			VALUES ($2, 'plants.waterings', 'plants', '2027-01-04', $1, $1)`, []any{fed.Goal.ID}},
		{"an offer key with no dot", "goal_sources_offer_key_check", `
			INSERT INTO goal_sources (goal_id, offer_key, module, reads_from, ended_on, created_at, updated_at)
			VALUES ($2, 'plants', 'plants', '2027-01-04', '2027-01-05', $1, $1)`, []any{fed.Goal.ID}},
		{"a module that is not the key's first part", "goal_sources_module_key_check", `
			INSERT INTO goal_sources (goal_id, offer_key, module, reads_from, ended_on, created_at, updated_at)
			VALUES ($2, 'plants.waterings', 'garden', '2027-01-04', '2027-01-05', $1, $1)`, []any{fed.Goal.ID}},
		{"an end before the first day read", "goal_sources_ended_check", `
			INSERT INTO goal_sources (goal_id, offer_key, module, reads_from, ended_on, created_at, updated_at)
			VALUES ($2, 'plants.waterings', 'plants', '2027-01-04', '2027-01-03', $1, $1)`, []any{fed.Goal.ID}},
		{"a pick that is not an object", "goal_sources_picked_check", `
			INSERT INTO goal_sources (goal_id, offer_key, module, picked, reads_from, ended_on, created_at, updated_at)
			VALUES ($2, 'plants.waterings', 'plants', '["fern"]', '2027-01-04', '2027-01-05', $1, $1)`, []any{fed.Goal.ID}},
		{"a state it does not know", "goal_sources_state_check", `
			UPDATE goal_sources SET state = 'fine', updated_at = $1 WHERE id = $2`, []any{src.ID}},
		{"a fed entry someone recorded", "goal_entries_fed_by_nobody_check", `
			INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, origin, source_id, source_ref, recorded_by_id, created_at, updated_at)
			VALUES ($2, $3, '2027-01-05', 1000, 'source', $4, 'fern:9', $5, $1, $1)`, []any{fed.Goal.ID, track, src.ID, fam.alex.ID}},
		{"a fed entry with no ref", "goal_entries_source_ref_set_check", `
			INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, origin, source_id, created_at, updated_at)
			VALUES ($2, $3, '2027-01-05', 1000, 'source', $4, $1, $1)`, []any{fed.Goal.ID, track, src.ID}},
		{"a hand entry with a source", "goal_entries_source_check", `
			INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, source_id, created_at, updated_at)
			VALUES ($2, $3, '2027-01-05', 1000, $4, $1, $1)`, []any{fed.Goal.ID, track, src.ID}},
		{"a fed entry on another goal's source", "goal_entries_source_fkey", `
			INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, origin, source_id, source_ref, created_at, updated_at)
			VALUES ($2, $3, '2027-01-05', 1000, 'source', $4, 'fern:8', $1, $1)`, []any{fed.Goal.ID, track, otherSrc.ID}},
		{"a second live entry for one ref", "goal_entries_source_ref_key", `
			INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, origin, source_id, source_ref, created_at, updated_at)
			VALUES ($2, $3, '2027-01-06', 1000, 'source', $4, 'fern:1', $1, $1)`, []any{fed.Goal.ID, track, src.ID}},
		{"a live entry marked superseded", "goal_entries_superseded_check", `
			UPDATE goal_entries SET superseded_by_id = $2, updated_at = $1 WHERE id = $3`, []any{one.ID, live.ID}},
		{"a fed entry marked superseded", "goal_entries_superseded_check", `
			UPDATE goal_entries SET voided_at = $1, superseded_by_id = $2, updated_at = $1 WHERE id = $2`, []any{one.ID}},
		{"two entries superseded by one", "goal_entries_superseded_once_key", `
			UPDATE goal_entries SET voided_at = $1, superseded_by_id = $2, updated_at = $1 WHERE id = $3`, []any{one.ID, live.ID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			refusedFor(t, store.Exec(ctx, db, "bad row", tc.sql, append([]any{at}, tc.args...)...), tc.want)
		})
	}
}
