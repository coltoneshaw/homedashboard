package goals

import (
	"context"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// A target, a floor or a rhythm that changes is judged from the start of the
// next window (decision REV11): a week already gone keeps the number it was
// judged by, and so does the streak made of those weeks. What a change
// replaces is kept in goal_revisions, with who changed it.

// kernelRevision is a stored revision as the scoring kernel reads it.
func kernelRevision(r revisionRow) score.Revision {
	out := score.Revision{EffectiveOn: r.EffectiveOn, Field: score.Field(r.Field), OldIsEmpty: r.OldIsEmpty}
	if r.OldText != nil {
		out.OldText = *r.OldText
	}
	if r.OldMilli != nil {
		out.OldMilli = *r.OldMilli
	}
	return out
}

// takesEffectOn is the day a change made today is judged from: the first day
// after the window that holds today, or today itself for a goal with no
// window (a rhythm of each or whole that does not repeat).
func takesEffectOn(d score.Definition, today dates.Date) dates.Date {
	if _, to, ok := score.WindowOf(d, today); ok {
		return to.AddDays(1)
	}
	return today
}

// reviseTargets writes what each track's target and floor were before a change
// that sets new ones, for the days before it takes effect.
func reviseTargets(ctx context.Context, q store.Querier, goalID int64, was, changed []trackRow, on dates.Date, actor *int64, at time.Time) error {
	for i := range changed {
		old, now := was[i], changed[i]
		for _, f := range []struct {
			field    string
			was, now *quantity.Quantity
		}{
			{string(score.FieldTarget), old.TargetMilli, now.TargetMilli},
			{string(score.FieldFloor), old.FloorMilli, now.FloorMilli},
		} {
			if sameMilli(f.was, f.now) {
				continue
			}
			r := revisionRow{
				GoalID: goalID, TrackID: &old.ID, EffectiveOn: on, Field: f.field,
				OldMilli: f.was, OldIsEmpty: f.was == nil, CreatedByID: actor,
			}
			if err := insertRevision(ctx, q, r, at); err != nil {
				return err
			}
		}
	}
	return nil
}

// reviseRhythm writes what the pace was before a change of it.
func reviseRhythm(ctx context.Context, q store.Querier, goalID int64, was string, on dates.Date, actor *int64, at time.Time) error {
	r := revisionRow{GoalID: goalID, EffectiveOn: on, Field: string(score.FieldRhythm), OldText: &was, CreatedByID: actor}
	return insertRevision(ctx, q, r, at)
}

func sameMilli(a, b *quantity.Quantity) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// liveTracksOf is the rows of a goal's live numbers, as read.
func liveTracksOf(g *scoredGoal) []trackRow {
	out := make([]trackRow, len(g.tracks))
	for i, t := range g.tracks {
		out[i] = t.row
	}
	return out
}
