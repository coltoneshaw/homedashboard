package year

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// This file is every query the package makes, and it names three tables:
// goal_resets, goal_checkins and goal_checkin_tracks. A goal is read through
// the goals service, never here.

// resetRow is one week's reset.
type resetRow struct {
	ID         int64
	WeekMonday dates.Date
	FinishedAt *time.Time
}

const resetColumns = `id, week_monday, finished_at`

func scanReset(row store.Row) (resetRow, error) {
	var r resetRow
	err := row.Scan(&r.ID, &r.WeekMonday, &r.FinishedAt)
	return r, err
}

// getReset answers the reset of a week, or store.ErrNotFound when none was
// saved.
func getReset(ctx context.Context, q store.Querier, monday dates.Date) (resetRow, error) {
	return store.QueryOne(ctx, q, "get goal reset", scanReset,
		`SELECT `+resetColumns+` FROM goal_resets WHERE week_monday = $1`, monday)
}

// saveReset writes the reset of a week, making it when it is missing. A
// finished reset keeps the moment it was first finished; one that is not
// finished is not.
func saveReset(ctx context.Context, q store.Querier, monday dates.Date, finished bool, at time.Time) (resetRow, error) {
	var finishedAt *time.Time
	if finished {
		finishedAt = &at
	}
	return store.QueryOne(ctx, q, "save goal reset", scanReset, `
		INSERT INTO goal_resets (week_monday, finished_at, created_at, updated_at)
		VALUES ($1, $2, $3, $3)
		ON CONFLICT (week_monday) DO UPDATE
		SET finished_at = CASE WHEN $2::timestamptz IS NULL THEN NULL
		                       ELSE COALESCE(goal_resets.finished_at, $2::timestamptz) END,
		    updated_at = $3
		RETURNING `+resetColumns, monday, finishedAt, at)
}

// notesOf answers the note of each goal at a reset, by goal id.
func notesOf(ctx context.Context, q store.Querier, resetID int64) (map[int64]string, error) {
	type note struct {
		goalID int64
		text   string
	}
	rows, err := store.QueryAll(ctx, q, "list goal check-ins", func(row store.Row) (note, error) {
		var n note
		err := row.Scan(&n.goalID, &n.text)
		return n, err
	}, `SELECT goal_id, note FROM goal_checkins WHERE reset_id = $1`, resetID)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]string, len(rows))
	for _, n := range rows {
		out[n.goalID] = n.text
	}
	return out, nil
}

// saveCheckin writes the note on a goal at a reset and answers the check-in's
// id and whether this call made it.
func saveCheckin(ctx context.Context, q store.Querier, resetID, goalID int64, note string, at time.Time) (id int64, isNew bool, err error) {
	type made struct {
		id    int64
		isNew bool
	}
	m, err := store.QueryOne(ctx, q, "save goal check-in", func(row store.Row) (made, error) {
		var m made
		err := row.Scan(&m.id, &m.isNew)
		return m, err
	}, `
		INSERT INTO goal_checkins (reset_id, goal_id, note, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $4)
		ON CONFLICT (reset_id, goal_id) DO UPDATE SET note = EXCLUDED.note, updated_at = EXCLUDED.updated_at
		RETURNING id, (xmax = 0)`, resetID, goalID, note, at)
	return m.id, m.isNew, err
}

// seenTrack is what one track showed.
type seenTrack struct {
	trackID int64
	health  string
	percent *int
}

// saveSeen writes what a track showed when its check-in was made. It is
// written once and never changed.
func saveSeen(ctx context.Context, q store.Querier, checkinID int64, t seenTrack, at time.Time) error {
	err := store.Exec(ctx, q, "save what a track showed", `
		INSERT INTO goal_checkin_tracks (checkin_id, track_id, health_seen, percent_seen, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (checkin_id, track_id) DO NOTHING`, checkinID, t.trackID, t.health, t.percent, at)
	if err != nil {
		return fmt.Errorf("year: %w", err)
	}
	return nil
}

// saveSeenTracks writes what each track of a goal showed at a check-in's
// first save. A percent is the track's parts per thousand, rounded to a
// whole percent, and is left out for a track with no target.
func saveSeenTracks(ctx context.Context, q store.Querier, checkinID int64, g *goals.ResetGoal, at time.Time) error {
	for _, t := range g.Tracks {
		seen := seenTrack{trackID: t.TrackID, health: t.Health}
		if t.PerMille != nil {
			seen.percent = new((*t.PerMille + 5) / 10)
		}
		if err := saveSeen(ctx, q, checkinID, seen, at); err != nil {
			return err
		}
	}
	return nil
}
