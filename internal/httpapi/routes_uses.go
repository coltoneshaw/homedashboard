package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerUses wires what uses a module or a thing, for the warning before a
// parent switches a module off or hides a thing.
func (s *Server) registerUses(api huma.API) {
	huma.Register(api, kit.Op("get-module-uses", http.MethodGet, "/modules/{id}/uses",
		"What uses a module", "Modules", auth.CapParent,
		kit.Describe("The goals with a live source on the module, each once, and how many tiles use it: tiles "+
			"of its own widgets on every board, and tiles of other modules that follow one of its outputs. "+
			"Goals the asker may not see are counted in hiddenGoals, not named. A module that is off answers "+
			"the same, since that is the warning for switching it off.")), s.getModuleUses)
	huma.Register(api, kit.Op("get-visibility-uses", http.MethodGet, "/visibility/{thing}/uses",
		"What uses a thing", "Visibility", auth.CapParent,
		kit.Describe("The goals whose live source's pick names the thing or one it is in, and the tiles whose "+
			"follow reads it. These goals keep showing to whoever they were shared with when the thing is "+
			"hidden. A tile of the thing's own widget is not counted.")), s.getVisibilityUses)
}

type usesOutput struct {
	Body wire.Uses
}

type moduleUsesInput struct {
	ID string `path:"id" pattern:"^[a-z][a-z0-9]{0,29}$" doc:"The module, such as meals"`
}

func (s *Server) getModuleUses(ctx context.Context, in *moduleUsesInput) (*usesOutput, error) {
	m, ok := s.mods.Find(in.ID)
	if !ok || !s.listed(&m) {
		return nil, kit.Fail(ctx, s.log, store.ErrNotFound)
	}
	own := map[string]bool{}
	for _, w := range m.Widgets {
		own[w.ID] = true
	}
	d := s.mods.Deps()
	out, err := s.goalUses(ctx, d, home.GoalUseQuery{Module: m.ID})
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	tiles, err := s.countTiles(ctx, func(widget string, f follow) (bool, error) {
		if own[widget] {
			return true, nil
		}
		return f.module(d) == m.ID, nil
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out.Tiles = tiles
	return &usesOutput{Body: out}, nil
}

func (s *Server) getVisibilityUses(ctx context.Context, in *visibilityThing) (*usesOutput, error) {
	things, err := s.things(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if !slices.ContainsFunc(things, func(t wire.VisibleThing) bool { return t.ID == in.Thing }) {
		return nil, kit.Fail(ctx, s.log, store.ErrNotFound)
	}
	parents := parentsOf(things)
	d := s.mods.Deps()
	out, err := s.goalUses(ctx, d, home.GoalUseQuery{Thing: in.Thing})
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	tiles, err := s.countTiles(ctx, func(_ string, f follow) (bool, error) {
		return f.reads(ctx, d, parents, in.Thing)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out.Tiles = tiles
	return &usesOutput{Body: out}, nil
}

// goalUses is the goals that use it, as Goals answers for this reader.
func (s *Server) goalUses(ctx context.Context, d home.Deps, q home.GoalUseQuery) (wire.Uses, error) {
	out := wire.Uses{Goals: []wire.GoalUse{}}
	if d.Src == nil || d.Src.GoalUser == nil {
		return out, nil
	}
	got, err := d.Src.GoalUser.GoalUses(ctx, q)
	if err != nil {
		return out, fmt.Errorf("httpapi: goal uses: %w", err)
	}
	for _, g := range got.Goals {
		out.Goals = append(out.Goals, wire.GoalUse{ID: g.ID, Title: g.Title})
	}
	out.HiddenGoals = got.Hidden
	return out, nil
}

// countTiles counts the tiles on every board that uses says yes to, given
// the tile's widget and what it follows.
func (s *Server) countTiles(ctx context.Context, uses func(widget string, f follow) (bool, error)) (int, error) {
	tiles, err := s.db.BoardTiles(ctx)
	if err != nil {
		return 0, fmt.Errorf("httpapi: uses: %w", err)
	}
	var outputs []home.Output
	if d := s.mods.Deps(); d.Src != nil {
		outputs = d.Src.Outputs
	}
	n := 0
	for i := range tiles {
		ok, err := uses(tiles[i].Widget, followOf(tiles[i].Settings, outputs))
		if err != nil {
			return 0, err
		}
		if ok {
			n++
		}
	}
	return n, nil
}

// follow is what a tile's settings key "follow" holds: an OutputAsk, or a
// string metric key. The zero value follows nothing.
type follow struct {
	ask    *wire.OutputAsk
	metric string
}

// followOf reads a tile's follow. An old link an output reads
// (home.ResolveOldLink) is the ask it stands for, so it counts as the same
// tile sent the new way. Anything it cannot read follows nothing.
func followOf(settings []byte, outputs []home.Output) follow {
	var raw struct {
		Follow json.RawMessage `json:"follow"`
	}
	if len(settings) == 0 || json.Unmarshal(settings, &raw) != nil || len(raw.Follow) == 0 {
		return follow{}
	}
	var metric string
	if json.Unmarshal(raw.Follow, &metric) == nil {
		if o, picked, ok := home.ResolveOldLink(outputs, metric); ok {
			return follow{ask: &wire.OutputAsk{Key: o.Key, Picked: map[string][]string(picked)}}
		}
		return follow{metric: metric}
	}
	var ask wire.OutputAsk
	if json.Unmarshal(raw.Follow, &ask) == nil && ask.Key != "" {
		return follow{ask: &ask}
	}
	return follow{}
}

// module is the id of the module whose number the tile follows, or "". A
// metric key is named by what comes before its first dot.
func (f follow) module(d home.Deps) string {
	switch {
	case f.ask != nil:
		if d.Src != nil {
			if i := slices.IndexFunc(d.Src.Outputs, func(o home.Output) bool { return o.Key == f.ask.Key }); i >= 0 {
				return d.Src.Outputs[i].Module
			}
		}
		return ""
	case f.metric != "":
		mod, _, _ := strings.Cut(f.metric, ".")
		return mod
	}
	return ""
}

// reads says whether what the tile follows is about the thing: an ask
// through its output's Reveals for what was picked, a metric key through the
// things it is in.
func (f follow) reads(ctx context.Context, d home.Deps, parents map[string]string, thing string) (bool, error) {
	switch {
	case f.ask != nil:
		if d.Src == nil {
			return false, nil
		}
		i := slices.IndexFunc(d.Src.Outputs, func(o home.Output) bool { return o.Key == f.ask.Key })
		if i < 0 || d.Src.Outputs[i].Reveals == nil {
			return false, nil
		}
		chains, err := d.Src.Outputs[i].Reveals(ctx, home.GoalPicked(f.ask.Picked), f.ask.PersonID)
		if err != nil {
			return false, fmt.Errorf("httpapi: uses: %s reveals: %w", f.ask.Key, err)
		}
		return slices.ContainsFunc(chains, func(c []string) bool { return slices.Contains(c, thing) }), nil
	case f.metric != "":
		return slices.Contains(chainOf(parents, f.metric), thing), nil
	}
	return false, nil
}
