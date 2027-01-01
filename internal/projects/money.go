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

// A project's link to one budget category. The project keeps the budget
// app's id for it and nothing else: never an amount, never a name. Money is
// asked whether the category is there (home.MoneySeer), and a screen reads
// the amounts from Money itself (GET /money/categories/{ref}), which only a
// parent may. The link is a parent's alone: anyone else is sent a project
// as if it had none, and setting or clearing one tells what renaming a
// project tells, so nothing on the bus says a link moved.

func (s *Service) moneyRoutes(api huma.API) {
	huma.Register(api, kit.Op("set-project-money", http.MethodPut, "/projects/{id}/money",
		"Link a project to a budget category", "Projects", auth.CapParent, kit.Status(http.StatusNoContent),
		kit.Describe("Parents only. One category per project: setting one replaces the last. 404 for a category "+
			"Money does not have or the parent may not see. 409 on a project that is over. A template never carries "+
			"one."),
		changeTells), s.setMoney)
	huma.Register(api, kit.Op("clear-project-money", http.MethodDelete, "/projects/{id}/money/{ref}",
		"Drop a project's budget category", "Projects", auth.CapParent, kit.Status(http.StatusNoContent),
		kit.Describe("Parents only. Clears a category that is gone as well. 404 when the project is not linked to that "+
			"category. 409 on "+
			"a project that is over."),
		changeTells), s.clearMoney)
}

type setMoneyInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The project's id."`
	Body wire.ProjectMoneyInput
}

type clearMoneyInput struct {
	ID  int64  `path:"id" minimum:"1" doc:"The project's id."`
	Ref string `path:"ref" minLength:"1" maxLength:"100" doc:"The linked category's ref."`
}

func (s *Service) setMoney(ctx context.Context, in *setMoneyInput) (*struct{}, error) {
	ref := in.Body.Ref
	err := s.onProjectLists(ctx, in.ID, func(tx store.Tx, p *projectRow) error {
		seen, err := s.seenRefs(ctx, []string{ref})
		if err != nil {
			return err
		}
		if len(seen) == 0 {
			return store.ErrNotFound
		}
		return setProjectMoney(ctx, tx, p.id, ref, s.deps.Clock.Now())
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

func (s *Service) clearMoney(ctx context.Context, in *clearMoneyInput) (*struct{}, error) {
	err := s.onProjectLists(ctx, in.ID, func(tx store.Tx, p *projectRow) error {
		return clearProjectMoney(ctx, tx, p.id, in.Ref)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

// seenRefs is the categories of refs Money has and the reader may see;
// none when no module answers.
func (s *Service) seenRefs(ctx context.Context, refs []string) ([]string, error) {
	if len(refs) == 0 || s.deps.Src == nil || s.deps.Src.MoneySeer == nil {
		return nil, nil
	}
	seen, err := s.deps.Src.MoneySeer.SeenCategories(ctx, refs)
	if err != nil {
		return nil, fmt.Errorf("projects: money: %w", err)
	}
	return seen, nil
}

// seenMoney sets each project's money for a parent: its category, and
// whether Money no longer has it, asked of Money once for all of them. For
// anyone else it sets nothing and asks nothing.
func (s *Service) seenMoney(ctx context.Context, rows ...*projectRow) error {
	for _, p := range rows {
		p.money = nil
	}
	if !auth.From(ctx).Parent() {
		return nil
	}
	var refs []string
	for _, p := range rows {
		if p.linkedMoney != nil {
			refs = append(refs, *p.linkedMoney)
		}
	}
	seen, err := s.seenRefs(ctx, refs)
	if err != nil {
		return err
	}
	for _, p := range rows {
		if p.linkedMoney != nil {
			p.money = &moneyLink{ref: *p.linkedMoney, gone: !slices.Contains(seen, *p.linkedMoney)}
		}
	}
	return nil
}
