package goals

import (
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// What modules offer reaches Goals as data, through home.GoalOffer
// (docs/goals/architecture/04-plugin-seam.md). Goals branches on no module
// and no offer key: an offered type differs from another only by what its
// offer declares.

// registry is every goal type: the built-ins, then one for each offer in
// code, whether its module is on or not, so a goal whose module is off still
// draws as its own type. It is built on first use, because the offers are
// gathered after every service is made.
func (s *Service) registry() (*types.Registry, error) {
	s.typesOnce.Do(func() {
		var extra []types.Type
		offers := s.offersInCode()
		for i := range offers {
			t, err := typeOf(offers[i])
			if err != nil {
				s.typesErr = err
				return
			}
			extra = append(extra, t)
		}
		s.types, s.typesErr = types.NewRegistry(extra...)
		if s.typesErr != nil {
			s.typesErr = fmt.Errorf("goals: the offered types: %w", s.typesErr)
		}
	})
	return s.types, s.typesErr
}

// offersInCode is every offer the modules declared, their module set.
func (s *Service) offersInCode() []home.GoalOffer {
	if s.deps.Src == nil {
		return nil
	}
	return s.deps.Src.GoalOffers
}

// offer is the offer in code with a key, and whether there is one.
func (s *Service) offer(key string) (home.GoalOffer, bool) {
	offers := s.offersInCode()
	i := slices.IndexFunc(offers, func(o home.GoalOffer) bool { return o.Key == key })
	if i < 0 {
		return home.GoalOffer{}, false
	}
	return offers[i], true
}

// liveOffer is the offer with a key while its module is on, and whether
// there is one.
func (s *Service) liveOffer(ctx context.Context, key string) (home.GoalOffer, bool, error) {
	live, err := home.LiveGoalOffers(ctx, s.deps)
	if err != nil {
		return home.GoalOffer{}, false, fmt.Errorf("goals: live offers: %w", err)
	}
	i := slices.IndexFunc(live, func(o home.GoalOffer) bool { return o.Key == key })
	if i < 0 {
		return home.GoalOffer{}, false, nil
	}
	return live[i], true, nil
}

// typeOf is the goal type an offer becomes: the generic type of its shape,
// with what the offer declares in place of the generic's. An offer that is
// not well formed is an error.
func typeOf(o home.GoalOffer) (types.Type, error) {
	if err := home.ValidGoalOffer(o); err != nil {
		return types.Type{}, fmt.Errorf("goals: %w", err)
	}
	t := types.Generic(score.Shape(o.Shape))
	t.Key, t.Label, t.Blurb = o.Key, o.Label, o.Blurb
	t.Module, t.Hand, t.CatchUp = o.Module, types.Hand(o.Hand), o.CatchUp
	t.Weekdays, t.SuggestRhythm, t.Detail = false, "", nil
	t.Unit = types.Unit{Kind: types.UnitKind(o.Unit.Kind), Label: o.Unit.Label, LabelOne: o.Unit.LabelOne, Decimals: o.Unit.Decimals, Step: o.Unit.Step}
	t.QuickAdds = []quantity.Quantity{o.Unit.Step}
	switch score.Shape(o.Shape) {
	case score.ShapeTotal:
		t.Fixed.Direction = kit.Ptr(score.Direction(orWord(o.Direction, home.GoalAtLeast)))
		t.Counting = score.Counting(orWord(o.Counting, home.GoalCountSum))
		t.Log = types.LogAmount
		if t.Counting == score.CountDays {
			t.Log, t.Drawings, t.DefaultSize = types.LogTick, []types.Drawing{types.DrawDays, types.DrawPeriods, types.DrawNumber}, types.Size2x1
			t.QuickAdds = []quantity.Quantity{quantity.Scale}
		}
	case score.ShapeLevel:
		t.Fixed.Aggregate = kit.Ptr(score.Aggregate(orWord(o.Aggregate, home.GoalLatest)))
	case score.ShapeSteps, score.ShapeDate:
		// home.ValidGoalOffer allows only a total or a level.
	}
	if len(o.Frames) > 0 {
		t.Frames = nil
		for _, f := range o.Frames {
			t.Frames = append(t.Frames, score.Frame(f))
		}
	}
	t.Periods = nil
	for _, p := range o.Periods {
		t.Periods = append(t.Periods, score.Period(p))
	}
	if len(o.Drawings) > 0 {
		t.Drawings = nil
		for _, d := range o.Drawings {
			t.Drawings = append(t.Drawings, types.Drawing(d))
		}
	}
	if err := types.WellFormed(t); err != nil {
		return types.Type{}, fmt.Errorf("goals: offer %q: %w", o.Key, err)
	}
	return t, nil
}

// orWord is word, or fallback when it is empty.
func orWord(word, fallback string) string {
	if word == "" {
		return fallback
	}
	return word
}
