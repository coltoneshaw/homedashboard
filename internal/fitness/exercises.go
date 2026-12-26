package fitness

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

type exercisesInput struct {
	PersonID int64 `query:"personId" minimum:"1" required:"true" doc:"Whose exercises."`
}

type exercisesOutput struct{ Body wire.FitnessExercises }

// exercises is every exercise a person knows, filled as a session would start
// it, so adding one to a live session never asks for a weight the server
// knows.
func (s *Service) exercises(ctx context.Context, in *exercisesInput) (*exercisesOutput, error) {
	fail := func(err error) (*exercisesOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	people, _, err := s.visible(ctx)
	if err != nil {
		return fail(err)
	}
	if !canSee(people, in.PersonID) {
		return fail(fmt.Errorf("fitness: exercises of %d: %w", in.PersonID, store.ErrNotFound))
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fail(fmt.Errorf("fitness: exercises: %w", err))
	}
	h, err := loadHistory(ctx, s.deps.DB, in.PersonID, local.Today, local.Today)
	if err != nil {
		return fail(fmt.Errorf("fitness: exercises: %w", err))
	}
	return &exercisesOutput{Body: wire.FitnessExercises{Exercises: knownExercises(h, local.Today)}}, nil
}

// knownExercises is what the regulars plan, in the order they were made, then
// every other exercise lifted before day, by name.
func knownExercises(h *history, day dates.Date) []wire.FitnessExercise {
	regulars := make([]*regular, 0, len(h.regulars))
	for _, r := range h.regulars {
		regulars = append(regulars, r)
	}
	slices.SortFunc(regulars, func(a, b *regular) int { return cmp.Compare(a.ID, b.ID) })
	seen := map[string]bool{}
	out := []wire.FitnessExercise{}
	for _, r := range regulars {
		for i := range r.Lifts {
			planned := &r.Lifts[i]
			key := liftKey(planned.Exercise)
			if seen[key] {
				continue
			}
			seen[key] = true
			next, _ := nextWeight(planned, h.lastLift(planned.Exercise, day))
			out = append(out, wire.FitnessExercise{
				Name: planned.Exercise, Sets: planned.Sets, Reps: planned.Reps, Seconds: planned.Seconds, Tenths: next,
			})
		}
	}
	lifted := []wire.FitnessExercise{}
	for _, list := range []map[string][]liftSession{h.liftsBefore, h.lifts} {
		for key := range list {
			if seen[key] {
				continue
			}
			seen[key] = true
			if e, ok := liftedExercise(h.lastLift(key, day)); ok {
				lifted = append(lifted, e)
			}
		}
	}
	slices.SortFunc(lifted, func(a, b wire.FitnessExercise) int { return cmp.Compare(liftKey(a.Name), liftKey(b.Name)) })
	return append(out, lifted...)
}

// liftedExercise is an exercise no regular plans, as it was last lifted: as
// many working sets as then, the reps or seconds of the last, at the weight
// used. False when there is no last session or it held only warmups.
func liftedExercise(last *liftSession) (wire.FitnessExercise, bool) {
	if last == nil {
		return wire.FitnessExercise{}, false
	}
	sets := working(last.Sets)
	if len(sets) == 0 {
		return wire.FitnessExercise{}, false
	}
	next, _ := nextWeight(nil, last)
	end := sets[len(sets)-1]
	return wire.FitnessExercise{Name: last.Name, Sets: min(len(sets), 20), Reps: end.Reps, Seconds: end.Seconds, Tenths: next}, true
}
