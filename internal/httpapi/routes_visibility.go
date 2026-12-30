package httpapi

import (
	"context"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerVisibility wires who may see what.
func (s *Server) registerVisibility(api huma.API) {
	huma.Register(api, kit.Op("get-visibility", http.MethodGet, "/visibility", "Who may see what", "Visibility",
		auth.CapParent, kit.Describe("Everything the modules that are on keep that can be shown to some of the "+
			"family, their pages first, and every rule a parent has set. The nearest rule above a thing decides; "+
			"with none, the thing's own isOpen.")),
		s.getVisibility)
	huma.Register(api, kit.Op("put-visibility", http.MethodPut, "/visibility/{thing}", "Say who may see a thing", "Visibility",
		auth.CapParent, kit.Describe("Replaces the rule the thing had. A thing its module locked to the parents, "+
			"or anything in one, answers 409 to anything but parents."), kit.Tells("visibility.updated", s.visibilityTopics()...)),
		s.putVisibility)
	huma.Register(api, kit.Op("delete-visibility", http.MethodDelete, "/visibility/{thing}",
		"Put a thing back to who sees it by default", "Visibility", auth.CapParent,
		kit.Describe("A thing its module locked to the parents answers 409."), kit.Status(http.StatusNoContent), kit.Tells("visibility.updated", s.visibilityTopics()...)),
		s.deleteVisibility)
}

// lockedSentence is the 409 for opening a thing its module locked to the
// parents (kit.Show).
const lockedSentence = "This is for the parents only and cannot be opened."

type visibilityOutput struct {
	Body wire.Visibility
}

type visibilityThing struct {
	Thing string `path:"thing" pattern:"^[a-z0-9][a-zA-Z0-9._:-]{0,119}$" doc:"The thing, such as c-groceries or money.categories"`
}

// putVisibilityInput names the thing itself: huma does not read a path
// parameter from an embedded struct.
type putVisibilityInput struct {
	Thing string `path:"thing" pattern:"^[a-z0-9][a-zA-Z0-9._:-]{0,119}$" doc:"The thing, such as c-groceries or money.categories"`
	Body  wire.VisibilityInput
}

// things is every thing a parent can show or hide, from the modules that
// are on: their pages first, then the boards a parent made, then what each
// module keeps (home.Visibles), each with the thing it is in.
func (s *Server) things(ctx context.Context) ([]wire.VisibleThing, error) {
	out := []wire.VisibleThing{}
	// A module's pages come before what it keeps.
	all := s.mods.All()
	for i := range all {
		m := &all[i]
		if !s.listed(m) {
			continue
		}
		on, err := s.mods.Enabled(ctx, m.ID)
		if err != nil {
			return nil, err
		}
		if !on {
			continue
		}
		for _, t := range m.PageThings() {
			out = append(out, wire.VisibleThing{
				ID: t.ID, Name: t.Name, Module: m.ID, Parent: t.Parent, IsOpen: t.Open,
			})
		}
	}
	made, err := s.madeBoardThings(ctx)
	if err != nil {
		return nil, err
	}
	for _, t := range made {
		out = append(out, wire.VisibleThing{ID: t.ID, Name: t.Name, Module: madeBoardsModule, Parent: t.Parent, IsOpen: t.Open})
	}
	lists, err := kit.Lists(s.home).Things(ctx)
	if err != nil {
		return nil, err
	}
	for _, t := range lists {
		out = append(out, wire.VisibleThing{ID: t.ID, Name: t.Name, Module: kit.ListsModule, Parent: t.Parent, IsOpen: t.Open})
	}
	for _, from := range s.mods.Deps().Src.Visibles {
		on, err := s.mods.Enabled(ctx, from.Module)
		if err != nil {
			return nil, err
		}
		if !on {
			continue
		}
		things, err := from.Source.Things(ctx)
		if err != nil {
			return nil, err
		}
		for _, t := range things {
			out = append(out, wire.VisibleThing{
				ID: t.ID, Name: t.Name, Module: from.Module, Parent: t.Parent, IsOpen: t.Open,
			})
		}
	}
	return out, nil
}

// parentsOf maps each thing to the thing it is in, for chainOf.
func parentsOf(things []wire.VisibleThing) map[string]string {
	parents := make(map[string]string, len(things))
	for i := range things {
		parents[things[i].ID] = things[i].Parent
	}
	return parents
}

func (s *Server) visibility(ctx context.Context) (*visibilityOutput, error) {
	rules, err := s.db.VisibilityList(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	things, err := s.things(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := wire.Visibility{Things: things, Rules: make([]wire.VisibilityRule, 0, len(rules))}
	byID := make(map[string]store.VisibilityRule, len(rules))
	for _, r := range rules {
		byID[r.Thing] = r
		out.Rules = append(out.Rules, wire.VisibilityRule{Thing: r.Thing, Audience: r.Audience, PersonIDs: r.PersonIDs, IsLocked: r.Locked})
	}
	parents := parentsOf(out.Things)
	for i := range out.Things {
		t := &out.Things[i]
		e := kit.Resolve(byID, t.IsOpen, chainOf(parents, t.ID)...)
		t.Effective = wire.VisibilityAudience{Audience: e.Audience, PersonIDs: nonNil(e.PersonIDs)}
		if r, ok := byID[t.ID]; ok {
			t.Rule = &wire.VisibilityRule{Thing: r.Thing, Audience: r.Audience, PersonIDs: nonNil(r.PersonIDs), IsLocked: r.Locked}
		}
		// A rule above decides: there is no rule on the thing, or one on
		// something it is in is locked.
		if e.From != t.ID {
			t.InheritedFrom = e.From
		}
	}
	return &visibilityOutput{Body: out}, nil
}

// chainOf is a thing's id and then the id of each thing it is in, nearest
// first: the chain kit.Sight.Can is asked about. A parent that is not listed
// ends it, and so does a cycle.
func chainOf(parents map[string]string, id string) []string {
	chain := []string{id}
	for p := parents[id]; p != "" && len(chain) <= len(parents); p = parents[p] {
		chain = append(chain, p)
	}
	return chain
}

func nonNil(ids []int64) []int64 {
	if ids == nil {
		return []int64{}
	}
	return ids
}

func (s *Server) getVisibility(ctx context.Context, _ *struct{}) (*visibilityOutput, error) {
	return s.visibility(ctx)
}

func (s *Server) putVisibility(ctx context.Context, in *putVisibilityInput) (*visibilityOutput, error) {
	// A board or list under a module's thing has no rule of its own: who
	// sees it is who sees that thing, so a rule on it is refused, not kept
	// to be ignored.
	follows, err := s.db.ThingFollows(ctx, in.Thing)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if follows {
		return nil, kit.Fail(ctx, s.log, kit.Refuse("Set this on what it is part of."))
	}
	things, err := s.things(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	// What the thing is in, so a lock above it refuses a wider rule. A thing
	// no module lists now has nothing above it here; Resolve still holds a
	// lock above it when it is read.
	above := chainOf(parentsOf(things), in.Thing)[1:]
	err = s.db.VisibilityPut(ctx, store.VisibilityRule{
		Thing: in.Thing, Audience: in.Body.Audience, PersonIDs: in.Body.PersonIDs,
	}, above...)
	if err != nil {
		err = kit.When(err, store.ErrLocked, lockedSentence)
		return nil, kit.Fail(ctx, s.log, kit.When(err, store.ErrReferenced, "One of those people is not in the family."))
	}
	return s.visibility(ctx)
}

func (s *Server) deleteVisibility(ctx context.Context, in *visibilityThing) (*struct{}, error) {
	if err := s.db.VisibilityDelete(ctx, in.Thing); err != nil {
		return nil, kit.Fail(ctx, s.log, kit.When(err, store.ErrLocked, lockedSentence))
	}
	return nil, nil
}

// visibilityTopics are what a rule change tells: the rules and the modules'
// pages, the to-dos and the people (whose counts follow what a reader may see),
// the boards (a made board is a thing too, board.<key>),
// and every module that lists things (home.Visibles), because what
// each reads for someone follows the rule. A module's topic is its id.
func (s *Server) visibilityTopics() []string {
	topics := []string{"visibility", "modules", "todos", "people", "dashboard", kit.LogTopic}
	for _, from := range s.mods.Deps().Src.Visibles {
		if !slices.Contains(topics, from.Module) {
			topics = append(topics, from.Module)
		}
	}
	return topics
}
