package home

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// dayJobName is the job's name in logs and its key in worker_state.
const dayJobName = "day.changed"

// DayBound is a service whose reads depend on what day it is. It names the
// topics an open screen must fetch again when the local date rolls over, and
// internal/modules gathers them (Sources.DayTopics): the platform names no
// module.
type DayBound interface {
	DayTopics() []string
}

// DayJob returns the job that tells open screens the local day has changed.
// It runs every minute and remembers the last date it saw in worker_state, so
// it publishes once per midnight however often it runs, and a server that was
// down over midnight says so when it comes back.
func DayJob(d Deps) worker.Job {
	return worker.Job{
		Name:  dayJobName,
		Every: time.Minute,
		Run:   func(ctx context.Context) error { return dayTick(ctx, d) },
	}
}

func dayTick(ctx context.Context, d Deps) error {
	local, err := LocalNow(ctx, d)
	if err != nil {
		return err
	}
	today := local.Today.String()

	// One statement says whether this run is the one that moved the date, so
	// two copies (or an old leader and a new one) publish it once.
	changed, first, err := d.DB.WorkerStateAdvance(ctx, dayJobName, local.Now, "date", today)
	if err != nil {
		return fmt.Errorf("home: day job: %w", err)
	}
	// The first run has no earlier day to have changed from.
	if changed && !first {
		d.Bus.Publish(ctx, events.Event{Type: dayJobName, Topics: d.dayTopics()})
	}
	return nil
}

// dayTopics are the topics every day-bound service named.
func (d Deps) dayTopics() []string {
	if d.Src == nil {
		return nil
	}
	return d.Src.DayTopics
}
