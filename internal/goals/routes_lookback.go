package goals

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerLookback registers the look-back (P6.1).
func (s *Service) registerLookback(api huma.API) {
	huma.Register(api, kit.Op("get-goal-lookback", http.MethodGet, "/goal-lookback",
		"Looking back over a range of days", tag, auth.CapWall,
		kit.Describe("The containers, live and put away, that held a goal whose life touches the range, each with "+
			"how its goals stood, and one line for each goal: how it stood at the end and what happened inside the "+
			"range, in words. Both dates, or neither: with a container and no dates, the container's own; with "+
			"nothing, the first live container that has dates, else this year so far. The range has no limit. "+
			"Only what the reader may see; isMoreForParents says whether anything was left out.")),
		s.getGoalLookback)
}

type lookbackInput struct {
	From        string `query:"from" doc:"The first day of the range, as YYYY-MM-DD; with to, or not at all." example:"2027-01-01"`
	To          string `query:"to" doc:"The last day of the range, included; later than today is read as today." example:"2027-12-31"`
	ContainerID int64  `query:"containerId" minimum:"1" doc:"Only this container and what is under it."`
}

type lookbackOutput struct {
	Body wire.GoalLookback
}

func (s *Service) getGoalLookback(ctx context.Context, in *lookbackInput) (*lookbackOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var root containerRow
	if in.ContainerID != 0 {
		if root, err = v.container(in.ContainerID); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
	}
	from, to, err := s.lookbackRange(ctx, v, in, root)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	body, err := s.lookback(ctx, v, from, to, in.ContainerID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &lookbackOutput{Body: body}, nil
}

// lookbackRange is the days a request asks about (P6.1, "Which range is
// read"). A day later than today is read as today.
func (s *Service) lookbackRange(ctx context.Context, v *view, in *lookbackInput, root containerRow) (from, to dates.Date, err error) {
	switch {
	case in.From != "" && in.To != "":
		if from, err = kit.ParseDate("from", in.From); err != nil {
			return from, to, err
		}
		if to, err = kit.ParseDate("to", in.To); err != nil {
			return from, to, err
		}
		if from.After(to) {
			return from, to, kit.Invalid("from is after to: give the first day first.")
		}
	case in.From != "" || in.To != "":
		return from, to, kit.Invalid("Give both from and to, or neither.")
	case root.ID != 0 && !root.StartOn.IsZero() && !root.EndOn.IsZero():
		from, to = root.StartOn, root.EndOn
	case root.ID != 0:
		if _, away := v.tree.PutAwayOn(root.ID); away {
			if from, to, err = s.putAwayRange(ctx, v, root); err != nil {
				return from, to, err
			}
			break
		}
		from, to = s.defaultRange(v)
	default:
		from, to = s.defaultRange(v)
	}
	if to.After(v.today) {
		to = v.today
	}
	return from, to, nil
}

// defaultRange is the dates of the first live top container that has dates of
// its own, or else this calendar year so far.
func (s *Service) defaultRange(v *view) (from, to dates.Date) {
	for _, id := range v.tree.children[0] {
		c := v.tree.byID[id]
		if _, away := v.tree.PutAwayOn(c.ID); away || c.StartOn.IsZero() || c.EndOn.IsZero() {
			continue
		}
		if v.sight.Can(true, v.tree.containerChain(c.ID)...) {
			return c.StartOn, c.EndOn
		}
	}
	return dates.New(v.today.Year, 1, 1), v.today
}

// putAwayRange is a put-away container with no dates of its own: from its
// earliest goal's start to the day it was put away. Goals count by where they
// were as well as where they are.
func (s *Service) putAwayRange(ctx context.Context, v *view, c containerRow) (from, to dates.Date, err error) {
	on, _ := v.tree.PutAwayOn(c.ID)
	rows, err := listGoalsOverlapping(ctx, s.deps.DB, dates.New(1, 1, 1), on)
	if err != nil {
		return from, to, fmt.Errorf("goals: look-back range: %w", err)
	}
	ids := make([]int64, len(rows))
	for i := range rows {
		ids[i] = rows[i].ID
	}
	moves, err := listContainerMoves(ctx, s.deps.DB, ids)
	if err != nil {
		return from, to, fmt.Errorf("goals: look-back range: %w", err)
	}
	under := v.tree.Under(c.ID)
	from = on
	for i := range rows {
		g := &rows[i]
		held := slices.Contains(under, g.ContainerID) || slices.ContainsFunc(moves, func(m revisionRow) bool {
			return m.GoalID == g.ID && m.OldContainerID != nil && slices.Contains(under, *m.OldContainerID)
		})
		if held && g.StartOn.Before(from) {
			from = g.StartOn
		}
	}
	return from, on, nil
}
