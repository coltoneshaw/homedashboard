package goals

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// aSourceOn binds the offer example.waterings to a goal, from the fixture day.
func aSourceOn(t *testing.T, db *store.DB, g goalRow) sourceRow {
	t.Helper()
	src, err := sourceInsert(t.Context(), db, sourceRow{
		GoalID: g.ID, OfferKey: "example.waterings", Module: "example", ReadsFrom: fixtureDay,
	}, db.Now())
	if err != nil {
		t.Fatal(err)
	}
	return src
}

// fedOn is a fed entry of a source, on a track's goal.
func fedOn(src sourceRow, track trackRow, day dates.Date, ref string, value quantity.Quantity) entryRow {
	return entryRow{
		GoalID: track.GoalID, TrackID: track.ID, OnDate: day, ValueMilli: value, PersonID: track.PersonID,
		SourceID: &src.ID, SourceRef: ref,
	}
}

func TestGoalSourceSchemaRefusesBadRows(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := db.Now()
	fam := aFamily(t, db)
	top := aContainer(t, db, named("Top"))
	a := aCount(t, db, placedIn(top), forEach(fam.finn))
	b := aCount(t, db, placedIn(top), forEach(fam.finn))
	srcA := aSourceOn(t, db, a.Goal)
	srcB := aSourceOn(t, db, b.Goal)
	trackA, trackB := a.Tracks[0], b.Tracks[0]

	fed, err := entryInsertFed(ctx, db, fedOn(srcA, trackA, fixtureDay, "ref-1", quantity.Scale), at)
	if err != nil {
		t.Fatalf("a good fed entry was refused: %v", err)
	}
	hand := logged(t, db, trackA, fixtureDay, quantity.Scale)
	twoFed, err := entryInsertFed(ctx, db, fedOn(srcA, trackA, fixtureDay, "ref-2", quantity.Scale), at)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entrySupersede(ctx, db, hand.ID, fed.ID, at); err != nil {
		t.Fatalf("a good supersede was refused: %v", err)
	}
	otherHand := logged(t, db, trackA, fixtureDay, quantity.Scale)
	liveHand := logged(t, db, trackA, fixtureDay, quantity.Scale)

	const sourceSQL = `INSERT INTO goal_sources (goal_id, offer_key, module, reads_from, ended_on, created_at, updated_at)
		VALUES ($2, $3, $4, '2027-01-04', $5, $1, $1)`
	const fedSQL = `INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, person_id, origin, source_id,
			source_ref, recorded_by_id, created_at, updated_at)
		VALUES ($2, $3, '2027-01-05', 1000, (SELECT person_id FROM goal_tracks WHERE id = $3), $4, $5, $6, $7, $1, $1)`
	var none *int64
	refusals := []struct {
		name string
		want string
		sql  string
		args []any
	}{
		{
			"a second live source for a goal", "goal_sources_live_key", sourceSQL,
			[]any{at, a.Goal.ID, "example.other", "example", none},
		},
		{
			"an offer key with no dot", "goal_sources_offer_key_check", sourceSQL,
			[]any{at, a.Goal.ID, "example", "example", dates.New(2027, 1, 5)},
		},
		{
			"a module that is not the key's first part", "goal_sources_check1", sourceSQL,
			[]any{at, a.Goal.ID, "example.waterings", "other", dates.New(2027, 1, 5)},
		},
		{
			"a source that ended before it began", "goal_sources_check", sourceSQL,
			[]any{at, a.Goal.ID, "example.waterings", "example", dates.New(2027, 1, 1)},
		},
		{
			"a fed entry with a recorder", "goal_entries_fed_by_nobody_check", fedSQL,
			[]any{at, a.Goal.ID, trackA.ID, "source", srcA.ID, "ref-9", *trackA.PersonID},
		},
		{
			"a fed entry with no ref", "goal_entries_source_ref_set_check", fedSQL,
			[]any{at, a.Goal.ID, trackA.ID, "source", srcA.ID, "", none},
		},
		{
			"a hand entry with a source", "goal_entries_source_check", fedSQL,
			[]any{at, a.Goal.ID, trackA.ID, "hand", srcA.ID, "", none},
		},
		{
			"a fed entry on another goal's source", "goal_entries_source_fkey", fedSQL,
			[]any{at, b.Goal.ID, trackB.ID, "source", srcA.ID, "ref-9", none},
		},
		{
			"a second live entry for one ref", "goal_entries_source_ref_key", `
			INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, person_id, origin, source_id, source_ref,
				created_at, updated_at)
			VALUES ($2, $3, '2027-01-05', 1000, (SELECT person_id FROM goal_tracks WHERE id = $3), 'source', $4, 'ref-1', $1, $1)`,
			[]any{at, a.Goal.ID, trackA.ID, srcA.ID},
		},
		{
			"a superseded entry that is live", "goal_entries_superseded_check",
			`UPDATE goal_entries SET updated_at = $1, superseded_by_id = $2 WHERE id = $3`,
			[]any{at, fed.ID, liveHand.ID},
		},
		{
			"a fed entry that is superseded", "goal_entries_superseded_check",
			`UPDATE goal_entries SET voided_at = $1, superseded_by_id = $2 WHERE id = $3`,
			[]any{at, hand.ID, twoFed.ID},
		},
		{
			"two entries superseded by one", "goal_entries_superseded_once_key",
			`UPDATE goal_entries SET voided_at = $1, superseded_by_id = $2 WHERE id = $3`,
			[]any{at, fed.ID, otherHand.ID},
		},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			refusedFor(t, store.Exec(ctx, db, tt.name, tt.sql, tt.args...), tt.want)
		})
	}
	_ = srcB
}

func TestSourceQueries(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := db.Now()
	fam := aFamily(t, db)
	top := aContainer(t, db, named("Top"))
	open := aCount(t, db, placedIn(top), forEach(fam.finn))
	closed := aCount(t, db, placedIn(top), forEach(fam.finn), closedOn(fixtureDay, "dropped"))
	archived := aCount(t, db, placedIn(top), forEach(fam.finn))
	ended := aCount(t, db, placedIn(top), forEach(fam.finn))
	if err := store.ExecOne(ctx, db, "archive", `UPDATE goals SET archived_at = $2 WHERE id = $1`, archived.Goal.ID, at); err != nil {
		t.Fatal(err)
	}
	today := fixtureDay.AddDays(10)

	srcOpen := aSourceOn(t, db, open.Goal)
	aSourceOn(t, db, closed.Goal)
	aSourceOn(t, db, archived.Goal)
	srcEnded := aSourceOn(t, db, ended.Goal)

	t.Run("the live source of a goal", func(t *testing.T) {
		got, err := sourceLiveForGoal(ctx, db, open.Goal.ID)
		if err != nil || got.ID != srcOpen.ID || got.State != "ok" || string(got.Picked) != "{}" {
			t.Fatalf("got %+v, %v", got, err)
		}
		if _, err := sourceLiveForGoal(ctx, db, 0); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("a goal with no source: %v", err)
		}
	})

	t.Run("state, paused and reads-from are set", func(t *testing.T) {
		readAt := at.Add(time.Hour).Truncate(time.Microsecond)
		if err := sourceSetState(ctx, db, srcOpen.ID, "partial", "1 of 2 gone", readAt, at); err != nil {
			t.Fatal(err)
		}
		if err := sourceSetPaused(ctx, db, srcOpen.ID, today, at); err != nil {
			t.Fatal(err)
		}
		if err := sourceSetReadsFrom(ctx, db, srcOpen.ID, fixtureDay.AddDays(1), at); err != nil {
			t.Fatal(err)
		}
		got, err := sourceLiveForGoal(ctx, db, open.Goal.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.State != "partial" || got.StateDetail != "1 of 2 gone" || got.PausedOn != today ||
			got.ReadsFrom != fixtureDay.AddDays(1) || got.LastReadAt == nil || !got.LastReadAt.Equal(readAt) {
			t.Fatalf("got %+v", got)
		}
		if err := sourceSetPaused(ctx, db, srcOpen.ID, dates.Date{}, at); err != nil {
			t.Fatal(err)
		}
		if got, _ = sourceLiveForGoal(ctx, db, open.Goal.ID); !got.PausedOn.IsZero() {
			t.Fatalf("paused was not cleared: %+v", got)
		}
		if err := sourceSetState(ctx, db, 0, "ok", "", at, at); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("a source that is not there: %v", err)
		}
	})

	t.Run("a source is locked and ended, never deleted", func(t *testing.T) {
		err := db.InTx(ctx, func(tx store.Tx) error {
			locked, err := sourceLock(ctx, tx, srcEnded.ID)
			if err != nil || locked.ID != srcEnded.ID {
				t.Fatalf("lock: %+v, %v", locked, err)
			}
			return sourceEnd(ctx, tx, srcEnded.ID, fixtureDay.AddDays(2), at)
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := sourceLiveForGoal(ctx, db, ended.Goal.ID); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("an ended source is not live: %v", err)
		}
		if err := sourceEnd(ctx, db, srcEnded.ID, today, at); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("ending an ended source: %v", err)
		}
	})

	t.Run("sourcesReadable leaves out closed and archived goals and rows ended before yesterday", func(t *testing.T) {
		got, err := sourcesReadable(ctx, db, "", fixtureDay.AddDays(3))
		if err != nil {
			t.Fatal(err)
		}
		if ids := sourceIDs(got); !slices.Equal(ids, []int64{srcOpen.ID, srcEnded.ID}) {
			t.Fatalf("on the day after it ended, got %v want %v", ids, []int64{srcOpen.ID, srcEnded.ID})
		}
		got, err = sourcesReadable(ctx, db, "", today)
		if err != nil {
			t.Fatal(err)
		}
		if ids := sourceIDs(got); !slices.Equal(ids, []int64{srcOpen.ID}) {
			t.Fatalf("a week after it ended, got %v want %v", ids, []int64{srcOpen.ID})
		}
		if got, _ = sourcesReadable(ctx, db, "example", today); len(got) != 1 {
			t.Fatalf("for its module: %+v", got)
		}
		if got, _ = sourcesReadable(ctx, db, "nothing", today); len(got) != 0 {
			t.Fatalf("for a module with none: %+v", got)
		}
		modules, err := sourcesModules(ctx, db, today)
		if err != nil || !slices.Equal(modules, []string{"example"}) {
			t.Fatalf("modules %v, %v", modules, err)
		}
	})
}

func sourceIDs(rows []sourceRow) []int64 {
	out := make([]int64, len(rows))
	for i, r := range rows {
		out[i] = r.ID
	}
	return out
}

func TestFedEntryQueries(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := db.Now()
	fam := aFamily(t, db)
	g := aCount(t, db, forEach(fam.finn))
	track := g.Tracks[0]
	src := aSourceOn(t, db, g.Goal)
	day, next := fixtureDay, fixtureDay.AddDays(1)

	fed, err := entryInsertFed(ctx, db, fedOn(src, track, day, "ref-1", quantity.Whole(2)), at)
	if err != nil {
		t.Fatal(err)
	}
	if fed.Origin != "source" || fed.RecordedByID != nil || fed.SourceID == nil || *fed.SourceID != src.ID ||
		fed.SourceRef != "ref-1" || string(fed.Detail) != "{}" {
		t.Fatalf("a fed entry came back as %+v", fed)
	}
	hand := logged(t, db, track, day, quantity.Whole(2))
	logged(t, db, track, next, quantity.Whole(1))

	t.Run("a fed entry is changed in place", func(t *testing.T) {
		changed := fed
		changed.OnDate, changed.ValueMilli, changed.Detail = next, quantity.Whole(3), []byte(`{"minutes":"5"}`)
		got, err := entryUpdateFed(ctx, db, changed, at)
		if err != nil || got.OnDate != next || got.ValueMilli != quantity.Whole(3) || string(got.Detail) != `{"minutes": "5"}` {
			t.Fatalf("got %+v, %v", got, err)
		}
		if _, err := entryUpdateFed(ctx, db, hand, at); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("a hand entry is not a fed entry: %v", err)
		}
		if _, err := entryUpdateFed(ctx, db, fed, at); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("live entries of a source and live hand entries of a day", func(t *testing.T) {
		got, err := entriesLiveOfSource(ctx, db, src.ID, day, next)
		if err != nil || len(got) != 1 || got[0].ID != fed.ID {
			t.Fatalf("got %+v, %v", got, err)
		}
		if got, _ = entriesLiveOfSource(ctx, db, src.ID, next, next); len(got) != 0 {
			t.Fatalf("outside the range: %+v", got)
		}
		hands, err := entriesLiveHandOn(ctx, db, track.ID, day)
		if err != nil || len(hands) != 1 || hands[0].ID != hand.ID {
			t.Fatalf("hand entries: %+v, %v", hands, err)
		}
	})

	t.Run("supersede, restore and void", func(t *testing.T) {
		got, err := entrySupersede(ctx, db, hand.ID, fed.ID, at)
		if err != nil || got.VoidedAt == nil || got.SupersededByID == nil || *got.SupersededByID != fed.ID {
			t.Fatalf("supersede: %+v, %v", got, err)
		}
		if hands, _ := entriesLiveHandOn(ctx, db, track.ID, day); len(hands) != 0 {
			t.Fatalf("a superseded entry is not live: %+v", hands)
		}
		if _, err := entrySupersede(ctx, db, hand.ID, fed.ID, at); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("superseding a voided entry: %v", err)
		}
		back, err := entryRestoreSuperseded(ctx, db, fed.ID, at)
		if err != nil || back.ID != hand.ID || back.VoidedAt != nil || back.SupersededByID != nil {
			t.Fatalf("restore: %+v, %v", back, err)
		}
		if _, err := entryRestoreSuperseded(ctx, db, fed.ID, at); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("restoring what took nothing: %v", err)
		}
		if err := entryVoidFed(ctx, db, fed.ID, at); err != nil {
			t.Fatal(err)
		}
		if err := entryVoidFed(ctx, db, fed.ID, at); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("voiding a voided entry: %v", err)
		}
		if err := entryVoidFed(ctx, db, hand.ID, at); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("a hand entry is not voided as a fed one: %v", err)
		}
	})
}
