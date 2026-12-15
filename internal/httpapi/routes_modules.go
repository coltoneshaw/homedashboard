package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerModules wires which parts of the dashboard this family has on.
func (s *Server) registerModules(api huma.API) {
	huma.Register(api, op("list-modules", http.MethodGet, "/modules", "The parts of the dashboard, on or off",
		"Modules", auth.CapWall), s.listModules)
	huma.Register(api, op("update-module", http.MethodPut, "/modules/{id}", "Switch a module on or off",
		"Modules", auth.CapParent,
		describe("A module that is off leaves the dock, its pages do not open and its tiles are not drawn. "+
			"Its data is kept. Today, People and Admin cannot be switched off.")), s.updateModule)
}

type moduleListOutput struct {
	Body wire.ModuleList
}

func (s *Server) moduleList(ctx context.Context) (wire.ModuleList, error) {
	switches, err := s.db.ModuleSwitches(ctx)
	if err != nil {
		return wire.ModuleList{}, err
	}
	all := modules.All()
	out := wire.ModuleList{Modules: make([]wire.Module, 0, len(all))}
	for _, m := range all {
		enabled, switched := switches[m.ID]
		out.Modules = append(out.Modules, wire.Module{
			ID:        m.ID,
			Name:      m.Name,
			About:     m.About,
			IsEnabled: m.Core || !switched || enabled,
			IsCore:    m.Core,
		})
	}
	return out, nil
}

func (s *Server) listModules(ctx context.Context, _ *struct{}) (*moduleListOutput, error) {
	list, err := s.moduleList(ctx)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return &moduleListOutput{Body: list}, nil
}

type updateModuleInput struct {
	ID   string `path:"id" pattern:"^[a-z][a-z0-9]{0,29}$" doc:"The module, such as meals"`
	Body wire.ModuleInput
}

func (s *Server) updateModule(ctx context.Context, in *updateModuleInput) (*moduleListOutput, error) {
	m, ok := modules.Find(in.ID)
	if !ok {
		return nil, huma.Error404NotFound("Not found")
	}
	if m.Core && !in.Body.IsEnabled {
		return nil, s.fail(ctx, home.Refused{Msg: m.Name + " cannot be switched off"})
	}
	if err := s.db.ModuleSwitch(ctx, m.ID, in.Body.IsEnabled); err != nil {
		return nil, s.fail(ctx, err)
	}
	s.publish(ctx, events.Event{Type: "module.updated", Topics: []string{"modules"}})
	list, err := s.moduleList(ctx)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return &moduleListOutput{Body: list}, nil
}
