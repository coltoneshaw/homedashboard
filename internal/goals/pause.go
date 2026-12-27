package goals

import (
	"context"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// endPause runs when a parent's pause ends, by resuming or closing the
// goal. The days it covered, from the day it began to yesterday, are one
// paused gap, so they are neither misses nor a broken streak. The goal's
// source was not read meanwhile: the days before the pause it was not read
// are a gap too, and its last read moves to now, as when a closed goal is
// opened again.
func endPause(ctx context.Context, tx store.Tx, g *scoredGoal, pausedOn, today dates.Date, loc *time.Location, now time.Time) error {
	if yesterday := today.AddDays(-1); !yesterday.Before(pausedOn) {
		if err := insertPausedGap(ctx, tx, g.row.ID, pausedOn, yesterday, now); err != nil {
			return err
		}
	}
	if g.source == nil {
		return nil
	}
	return reopenSource(ctx, tx, g.source.ID, pausedOn, loc, now)
}
