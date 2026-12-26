package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerPlus wires the household's order of the dock's plus button.
func (s *Server) registerPlus(api huma.API) {
	huma.Register(api, kit.Op("get-plus", http.MethodGet, "/plus", "What the plus button offers, in order", "Plus",
		auth.CapWall, kit.SameForEveryone(),
		kit.Describe("Only the actions a parent has ordered or hidden. An action that is not in the list is the screen's "+
			"to place.")), s.getPlus)
	huma.Register(api, kit.Op("put-plus", http.MethodPut, "/plus", "Order and hide what the plus button offers", "Plus",
		auth.CapParent,
		kit.Describe("Replaces the whole list. It only orders and hides: who may add each thing is still that module's "+
			"own rule."), kit.Tells("plus.changed", "plus")), s.putPlus)
}

type plusOutput struct {
	Body wire.PlusActions
}

func (s *Server) getPlus(ctx context.Context, _ *struct{}) (*plusOutput, error) {
	actions, err := s.db.PlusActions(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := wire.PlusActions{Actions: make([]wire.PlusAction, len(actions))}
	for i, a := range actions {
		out.Actions[i] = wire.PlusAction{ID: a.ID, On: a.IsOn}
	}
	return &plusOutput{Body: out}, nil
}

type putPlusInput struct {
	Body wire.PlusActions
}

func (s *Server) putPlus(ctx context.Context, in *putPlusInput) (*plusOutput, error) {
	actions := make([]store.PlusAction, len(in.Body.Actions))
	seen := make(map[string]bool, len(actions))
	for i, a := range in.Body.Actions {
		if seen[a.ID] {
			return nil, kit.Fail(ctx, s.log, kit.Invalid("Each action can be in the list only once."))
		}
		seen[a.ID] = true
		actions[i] = store.PlusAction{ID: a.ID, IsOn: a.On}
	}
	if err := s.db.PlusActionsSet(ctx, actions); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &plusOutput{Body: in.Body}, nil
}
