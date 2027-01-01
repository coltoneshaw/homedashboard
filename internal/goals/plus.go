package goals

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// oneTap reports whether a type can be logged with one tap and no more
// input: a total that is ticked or counted by hand. A list needs its step,
// a reading its number, a date has nothing to log.
func oneTap(t types.Type) bool {
	return t.Shape == score.ShapeTotal && (t.Log == types.LogTick || t.Log == types.LogAmount) && t.Hand != types.HandNone
}

// errNotOneTap is what a goal that cannot be logged in one tap says when
// asked to show under +.
func errNotOneTap() error {
	return kit.Invalid("This kind of goal cannot be logged in one tap.")
}

// registerPlus registers the light read of the + list.
func (s *Service) registerPlus(api huma.API) {
	huma.Register(api, kit.Op("list-goals-plus", http.MethodGet, "/goals/plus",
		"Goals to log from the + list", tag, auth.CapWall,
		kit.Describe("The open goals set to show under +, each number the reader may log with one tap through "+
			"POST /goals/{id}/entries (trackId and valueMilli, today). Only what the reader may see and log: "+
			"a screen with nobody signed in gets none. No scoring, no series, no cells.")), s.listGoalsPlus)
}

type plusOutput struct {
	Body wire.GoalPlusList
}

func (s *Service) listGoalsPlus(ctx context.Context, _ *struct{}) (*plusOutput, error) {
	out := wire.GoalPlusList{Items: []wire.GoalPlusItem{}}
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// Nobody signed in logs nothing by hand, so nothing is read.
	if !canLog(v.who, []int64{v.who.PersonID}) {
		return &plusOutput{Body: out}, nil
	}
	items, err := s.plusItems(ctx, v)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out.Items = items
	return &plusOutput{Body: out}, nil
}

// plusItems reads the goals that show under +, in a fixed number of queries.
func (s *Service) plusItems(ctx context.Context, v *view) ([]wire.GoalPlusItem, error) {
	items := []wire.GoalPlusItem{}
	registry, err := s.registry()
	if err != nil {
		return nil, err
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return nil, err
	}
	rows, err := listGoalsUnderPlus(ctx, s.deps.DB, v.today)
	if err != nil {
		return nil, fmt.Errorf("goals: plus: %w", err)
	}
	rows = slices.DeleteFunc(rows, func(g goalRow) bool {
		_, away := v.tree.PutAwayOn(g.ContainerID)
		return away || !oneTap(registry.For(g.TypeKey, score.Shape(g.Shape))) || !v.seen(places[g.ID].SeriesID, g.ContainerID)
	})
	if len(rows) == 0 {
		return items, nil
	}
	ids := make([]int64, len(rows))
	for i := range rows {
		ids[i] = rows[i].ID
	}
	tracks, err := listTracks(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("goals: plus: %w", err)
	}
	people, err := listGoalPeople(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("goals: plus: %w", err)
	}
	for i := range rows {
		g := rows[i]
		owners := slices.DeleteFunc(slices.Clone(people), func(p goalPersonRow) bool { return p.GoalID != g.ID })
		if !slices.ContainsFunc(owners, func(p goalPersonRow) bool { return p.Role == roleOwner }) {
			continue
		}
		for ti := range tracks {
			t := tracks[ti]
			if t.GoalID != g.ID || !t.EndedOn.IsZero() {
				continue
			}
			ids := logPersonIDs(g, t, owners, v.people, v.today)
			// The log route names a shared number's person as the one
			// signed in, so a reader not on it cannot tap it.
			if !canLog(v.who, ids) || (t.PersonID == nil && g.Audience != audienceHousehold && !slices.Contains(ids, v.who.PersonID)) {
				continue
			}
			title := g.ShortTitle
			if title == "" {
				title = g.Title
			}
			value := tapValue(g, registry.For(g.TypeKey, score.Shape(g.Shape)))
			items = append(items, wire.GoalPlusItem{
				GoalID: g.ID, TrackID: t.ID, Title: title, LogLabel: g.LogLabel, ValueMilli: value, PersonID: t.PersonID,
			})
		}
	}
	return items, nil
}
