package year

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// resetJob is the job's name, and the key of what it remembers.
const resetJob = "goals.reset"

// resetState is what the job remembers between runs: the Monday of the week
// whose notice it raised, empty when it has raised none. It is how a run
// knows what it raised, so it can take it down when the day is over.
type resetState struct {
	RaisedFor string `json:"raisedFor"`
}

// Jobs are what the reset does without being asked. The registry rests them
// while the module is off, so the job never checks its switch.
func (s *Service) Jobs() []worker.Job {
	return []worker.Job{{Name: resetJob, Every: 15 * time.Minute, Run: s.remind}}
}

// remind raises the reset's notice on the household's reset weekday and takes
// it down when the reset is finished, the day is over or the weekday was
// changed. It writes to the log only when it raised or cleared, and the entry
// names no goal: every enrolled screen reads every notice.
func (s *Service) remind(ctx context.Context) error {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fmt.Errorf("year: reset job: %w", err)
	}
	state, err := s.remembered(ctx)
	if err != nil {
		return err
	}
	monday := weekOf(local.Today)
	isResetDay := local.Today.Weekday() == local.Settings.ResetWeekday

	if state.RaisedFor == "" {
		if !isResetDay {
			return nil
		}
		finished, err := s.isFinished(ctx, monday)
		if err != nil || finished {
			return err
		}
		return s.raise(ctx, local, monday)
	}

	// Something is up. It is the same week's, today, only while today is the
	// reset's day and the week has not moved on.
	raised, err := dates.Parse(state.RaisedFor)
	if err != nil {
		return fmt.Errorf("year: reset job: stored state: %w", err)
	}
	finished, err := s.isFinished(ctx, raised)
	if err != nil {
		return err
	}
	switch {
	case finished: // the route took the notice down
		return s.remember(ctx, local.Now, resetState{})
	case isResetDay && raised.Compare(monday) == 0:
		return nil
	}
	started := s.deps.Clock.Now()
	if err := kit.Clear(ctx, s.deps, noticeReset, state.RaisedFor); err != nil {
		return err
	}
	if err := s.remember(ctx, local.Now, resetState{}); err != nil {
		return err
	}
	return s.record(ctx, started, "Took down the weekly reset notice", "cleared")
}

// raise puts the notice up for a week and remembers it.
func (s *Service) raise(ctx context.Context, local home.Local, monday dates.Date) error {
	started := s.deps.Clock.Now()
	_, err := kit.Raise(ctx, s.deps, store.NoticeParams{
		Type: noticeReset, Subject: monday.String(), Title: "The weekly reset is today",
	})
	if err != nil {
		return fmt.Errorf("year: reset job: %w", err)
	}
	if err := s.remember(ctx, local.Now, resetState{RaisedFor: monday.String()}); err != nil {
		return err
	}
	return s.record(ctx, started, "Raised the weekly reset notice", "raised")
}

// record is the one log entry a run makes: what it did and nothing of the
// goals.
func (s *Service) record(ctx context.Context, started time.Time, title, fact string) error {
	return kit.Record(ctx, s.deps, kit.Entry{
		Module: "goals", Kind: "reset", Title: title, Started: started, Facts: []kit.Fact{kit.Count(fact, 1)},
	})
}

// isFinished reports whether the reset of a week was finished.
func (s *Service) isFinished(ctx context.Context, monday dates.Date) (bool, error) {
	r, err := getReset(ctx, s.deps.DB, monday)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("year: reset job: %w", err)
	}
	return r.FinishedAt != nil, nil
}

// remembered reads what the job saved; nothing yet is the zero state.
func (s *Service) remembered(ctx context.Context) (resetState, error) {
	var st resetState
	ws, err := s.deps.DB.WorkerStateGet(ctx, resetJob)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return st, nil
	case err != nil:
		return st, fmt.Errorf("year: reset job: %w", err)
	}
	if err := json.Unmarshal(ws.Data, &st); err != nil {
		return st, fmt.Errorf("year: reset job: stored state: %w", err)
	}
	return st, nil
}

// remember saves what the job needs next run.
func (s *Service) remember(ctx context.Context, at time.Time, st resetState) error {
	if err := s.deps.DB.WorkerStateSet(ctx, resetJob, at, st); err != nil {
		return fmt.Errorf("year: reset job: %w", err)
	}
	return nil
}
