package types

import (
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/goals/score"
)

// TestCanBecome holds which type changes are edits and which replacements.
func TestCanBecome(t *testing.T) {
	t.Parallel()
	t.Run("can_become", func(t *testing.T) {
		t.Parallel()
		sentence := func(err error) string {
			var refused *RefusedError
			if !errors.As(err, &refused) {
				return ""
			}
			return refused.Sentence
		}
		const (
			shape = "That kind of goal keeps a different kind of number."
			log   = "That kind of goal is logged a different way."
		)
		want := map[[2]string]string{
			{"count", "habit"}: log, {"habit", "count"}: log,
		}
		for _, from := range builtIns() {
			d := ownDefinition(from)
			for _, to := range builtIns() {
				err := CanBecome(from, to, d)
				if from.Key == to.Key {
					if err != nil {
						t.Errorf("%s cannot stay itself: %v", from.Key, err)
					}
					continue
				}
				w, ok := want[[2]string{from.Key, to.Key}]
				if !ok {
					w = shape
				}
				if got := sentence(err); got != w {
					t.Errorf("%s to %s: %q, want %q", from.Key, to.Key, got, w)
				}
			}
		}

		count, offered := Generic(score.ShapeTotal), pages()
		byDate := ownDefinition(count)
		byDate.Frame, byDate.Rhythm = score.FrameByDate, score.RhythmMonth
		if err := CanBecome(offered, count, byDate); err != nil {
			t.Errorf("an offered sum of a count to count: %v", err)
		}
		if err := CanBecome(count, offered, byDate); err != nil {
			t.Errorf("count to an offered sum of a count: %v", err)
		}

		w := waterings()
		weekly := ownDefinition(w)
		if got := sentence(CanBecome(w, count, weekly)); got != log {
			t.Errorf("an offer that counts days to count: %q, want %q", got, log)
		}

		habit, _ := registry(t).Get("habit")
		onDays := ownDefinition(habit)
		onDays.Period, onDays.Rhythm, onDays.Weekdays = score.PeriodWeek, score.RhythmEach, 1|4
		if got := sentence(CanBecome(habit, w, onDays)); got != "That kind of goal does not keep to set days of the week." {
			t.Errorf("a habit on set days to a type without them: %q", got)
		}
		onDays.Weekdays = 0
		if err := CanBecome(habit, w, onDays); err != nil {
			t.Errorf("a habit with no set days to an offer that counts days: %v", err)
		}

		elsewhere := pages()
		elsewhere.Hand = HandNone
		if sentence(CanBecome(count, elsewhere, byDate)) == "" {
			t.Error("count may become a type kept only by its module")
		}
		capped := pages()
		capped.Fixed.Direction, capped.CatchUp = pin(score.AtMost), false
		if sentence(CanBecome(count, capped, byDate)) == "" {
			t.Error("a target may become a cap")
		}
		narrow := pages()
		narrow.Periods = []score.Period{score.PeriodMonth}
		repeating := ownDefinition(count)
		repeating.Frame, repeating.Period, repeating.Rhythm = score.FrameRepeating, score.PeriodWeek, score.RhythmWeek
		if sentence(CanBecome(count, narrow, repeating)) == "" {
			t.Error("a weekly goal may become a type that repeats only by the month")
		}
	})
}
