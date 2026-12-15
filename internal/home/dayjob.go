package home

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// dayJobName is the job's name in logs and its key in worker_state.
const dayJobName = "day.changed"

// DayChangedTopics are what an open screen refetches when the local date
// rolls over: everything whose answer depends on what day it is.
var DayChangedTopics = []string{"todos", "calendar", "meals", "goals", "themes"}

type dayJobState struct {
	Date string `json:"date"`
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

	state, err := d.DB.WorkerStateGet(ctx, dayJobName)
	first := errors.Is(err, store.ErrNotFound)
	if err != nil && !first {
		return fmt.Errorf("home: day job: %w", err)
	}
	var seen dayJobState
	if !first {
		if err := json.Unmarshal(state.Data, &seen); err != nil {
			return fmt.Errorf("home: day job: stored state: %w", err)
		}
		if seen.Date == today {
			return nil
		}
	}
	if err := d.DB.WorkerStateSet(ctx, dayJobName, local.Now, dayJobState{Date: today}); err != nil {
		return fmt.Errorf("home: day job: %w", err)
	}
	// The first run has no earlier day to have changed from.
	if !first {
		d.Bus.Publish(ctx, events.Event{Type: dayJobName, Topics: DayChangedTopics})
	}
	return nil
}
