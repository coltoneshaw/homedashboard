package projects

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// maxGoals is how many goals a project links to that the parent linking
// one may see. The links they may not see are not counted, so a refusal
// never tells them one is there.
const maxGoals = 6

// eventGoals is told when a project links to a goal or drops one.
const eventGoals = ID + ".goals"

func (s *Service) goalRoutes(api huma.API) {
	huma.Register(api, kit.Op("link-project-goal", http.MethodPost, "/projects/{id}/goals",
		"Link a project to a goal", "Projects", auth.CapParent, kit.Status(http.StatusNoContent),
		kit.Describe("Parents only. Links by the goal's series, as a goal tile follows it, so the link carries on "+
			"when the goal repeats. Linking again changes nothing. 404 for a goal the parent may not see or that is "+
			"not there. 409 on a project that is over, or with 6 goals linked that the parent sees. Removing the goal "+
			"removes the link; a template never carries one."),
		kit.Tells(eventGoals, ID)), s.linkGoal)
	huma.Register(api, kit.Op("unlink-project-goal", http.MethodDelete, "/projects/{id}/goals/{seriesId}",
		"Drop a project's link to a goal", "Projects", auth.CapParent, kit.Status(http.StatusNoContent),
		kit.Describe("Parents only. 404 when the project has no link to it or the parent may not see the goal. "+
			"409 on a project that is over."),
		kit.Tells(eventGoals, ID)), s.unlinkGoal)
}

type linkGoalInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The project's id."`
	Body wire.ProjectGoal
}

type projectGoalInput struct {
	ID       int64 `path:"id" minimum:"1" doc:"The project's id."`
	SeriesID int64 `path:"seriesId" minimum:"1" doc:"The goal's series id, as a goal tile names it."`
}

func (s *Service) linkGoal(ctx context.Context, in *linkGoalInput) (*struct{}, error) {
	series := in.Body.SeriesID
	err := s.onProjectLists(ctx, in.ID, func(tx store.Tx, p *projectRow) error {
		if !slices.Contains(p.goals, series) {
			seen, err := s.seen(ctx, []int64{series})
			if err != nil {
				return err
			}
			if len(seen) == 0 {
				return store.ErrNotFound
			}
			if len(p.goals) >= maxGoals {
				return kit.Refuse(fmt.Sprintf("A project links to at most %d goals.", maxGoals))
			}
		}
		return linkGoal(ctx, tx, p.id, series, s.deps.Clock.Now())
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

func (s *Service) unlinkGoal(ctx context.Context, in *projectGoalInput) (*struct{}, error) {
	err := s.onProjectLists(ctx, in.ID, func(tx store.Tx, p *projectRow) error {
		if !slices.Contains(p.goals, in.SeriesID) {
			return store.ErrNotFound
		}
		return unlinkGoal(ctx, tx, p.id, in.SeriesID)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

// seen is the goal series of ids the reader may see, asked of Goals; none
// when no module answers.
func (s *Service) seen(ctx context.Context, ids []int64) ([]int64, error) {
	if len(ids) == 0 || s.deps.Src == nil || s.deps.Src.GoalSeer == nil {
		return nil, nil
	}
	seen, err := s.deps.Src.GoalSeer.SeenGoals(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("projects: goals: %w", err)
	}
	return seen, nil
}

// seenGoals sets each project's goals: its links the reader may see, in the
// order linked, asked of Goals once for all of them.
func (s *Service) seenGoals(ctx context.Context, rows ...*projectRow) error {
	var ids []int64
	for _, p := range rows {
		ids = append(ids, p.linkedGoals...)
	}
	seen, err := s.seen(ctx, ids)
	if err != nil {
		return err
	}
	for _, p := range rows {
		p.goals = nil
		for _, id := range p.linkedGoals {
			if slices.Contains(seen, id) {
				p.goals = append(p.goals, id)
			}
		}
	}
	return nil
}
