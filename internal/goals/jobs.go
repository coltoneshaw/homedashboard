package goals

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// sourcesRead is the event the job publishes after a run that changed any
// entry, so every screen showing a goal reads it again.
const sourcesRead = "goals.sources.read"

// Jobs is the job that copies what modules offer into the goals made from
// it: each minute it reads the sources of the modules whose events marked
// them, and every source once an hour. The same run takes a person made
// inactive off their goals (takeOffInactive).
func (s *Service) Jobs() []worker.Job {
	return []worker.Job{{Name: "goals.sources", Every: time.Minute, Run: s.readSources}}
}

// Start marks every module, so the first run after a boot, or after Goals is
// switched back on, reads every source.
func (s *Service) Start(context.Context) error {
	s.dirty.markAll()
	return nil
}

// readSources is one run of the job.
func (s *Service) readSources(ctx context.Context) error {
	started := s.deps.Clock.Now()
	modules, all := s.dirty.take(started)
	// A failed people step is tried again next run and keeps no module
	// waiting: the reads go on, and the run answers both failures.
	var peopleErr error
	if s.dirty.takePeople() || all {
		if peopleErr = s.takeOffInactive(ctx); peopleErr != nil {
			s.dirty.markPeople()
		}
	}
	if !all && len(modules) == 0 {
		return peopleErr
	}
	return errors.Join(peopleErr, s.readModules(ctx, started, modules, all))
}

// readModules reads the sources of these modules, or of every module when
// all is true.
func (s *Service) readModules(ctx context.Context, started time.Time, modules []string, all bool) error {
	if all {
		modules = []string{""}
	}
	live, err := home.LiveGoalOffers(ctx, s.deps)
	if err != nil {
		return fmt.Errorf("goals: read sources: %w", err)
	}
	byKey := map[string]readCounts{}
	var failed []error
	failedBy := map[string]int{}
	for _, module := range modules {
		rows, err := listReadableSources(ctx, s.deps.DB, module)
		if err != nil {
			return fmt.Errorf("goals: read sources: %w", err)
		}
		for i := range rows {
			row := &rows[i]
			at := slices.IndexFunc(live, func(o home.GoalOffer) bool { return o.Key == row.OfferKey })
			if at < 0 {
				continue // its module is off, or the offer is gone from code
			}
			// A full pass reads every day; one an event marked, the recent ones.
			counts, err := s.readSource(ctx, row.ID, live[at], !all)
			if err != nil {
				failed = append(failed, err)
				failedBy[row.OfferKey]++
				s.dirty.mark(row.Module) // tried again next run
				continue
			}
			sum := byKey[row.OfferKey]
			sum.add(counts)
			byKey[row.OfferKey] = sum
		}
	}
	changed := false
	for _, c := range byKey {
		changed = changed || c.changed()
	}
	if changed {
		s.deps.Bus.Publish(ctx, events.Event{Type: sourcesRead, Topics: []string{moduleID, "todos", "people"}})
	}
	if !changed && len(failed) == 0 {
		return nil
	}
	err = kit.Record(ctx, s.deps, kit.Entry{
		Module: moduleID, Kind: "sources", Title: "Read the numbers goals follow", Started: started,
		Facts: sourceFacts(byKey, failedBy), Err: errors.Join(failed...),
	})
	if err != nil {
		return fmt.Errorf("goals: read sources: %w", err)
	}
	return nil
}

// sourceFacts are a run's counts, offer by offer, each labeled by the offer's
// key and a word. Counts only: never a value, a title or a pick.
func sourceFacts(byKey map[string]readCounts, failedBy map[string]int) []kit.Fact {
	keys := make([]string, 0, len(byKey)+len(failedBy))
	for k := range byKey {
		keys = append(keys, k)
	}
	for k := range failedBy {
		if _, ok := byKey[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	var out []kit.Fact
	for _, k := range keys {
		c := byKey[k]
		for _, f := range []struct {
			word string
			n    int
		}{
			{"written", c.Written},
			{"changed", c.Changed},
			{"voided", c.Voided},
			{"superseded", c.Superseded},
			{"restored", c.Restored},
			{"skipped", c.Skipped},
			{"failed", failedBy[k]},
		} {
			if f.n > 0 {
				out = append(out, kit.Count(k+" "+f.word, f.n))
			}
		}
	}
	return out
}
