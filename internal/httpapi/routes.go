package httpapi

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
)

// area is one group of endpoints and the module it belongs to.
type area struct {
	// module is the id of the module that owns the area. Empty for the
	// platform itself: sessions, people, boards and the rest of what every
	// module stands on, which is never switched off.
	module   string
	register func(huma.API)
}

// areas is every group of endpoints: the platform's, each in its own
// routes_<area>.go, and then whatever each module's services bring. A
// module's endpoints live with the module, not here.
func (s *Server) areas() []area {
	list := []area{
		{"", s.registerSystem},
		{"", s.registerSession},
		{"", s.registerAway},
		{"", s.registerSettings},
		{"", s.registerPlus},
		{"", s.registerPeople},
		{"", s.registerDevices},
		{"", s.registerHouseLink},
		{"", s.registerClaims},
		{"", s.registerSetup},
		{"", s.registerTodos},
		{"", s.registerBoards},
		{"", s.registerMadeBoards},
		{"", s.registerVisibility},
		{"", s.registerModules},
		{"", s.registerUses},
		{"", s.registerOutputs},
		{"", s.registerNotices},
		{"", s.registerIntegrations},
		{"", s.registerLogs},
		{"", s.registerPersonLog},
		{"", s.registerLists},
	}
	all := s.mods.All()
	for i := range all {
		m := &all[i]
		for _, svc := range m.Services {
			if router, ok := svc.(modules.Router); ok {
				list = append(list, area{m.ID, router.Routes})
			}
		}
	}
	return list
}

// registerAreas registers each area and marks what it added as the
// platform's or the module's. An operation that already says whose it is
// (kit.OwnedBy) keeps that. A SameForEveryone mark that cannot hold stops
// the server here, once each operation's parameters are known.
func registerAreas(api huma.API, list []area) {
	for _, a := range list {
		a.register(api)
		for _, item := range api.OpenAPI().Paths {
			for _, o := range []*huma.Operation{
				item.Get, item.Put, item.Post, item.Delete, item.Patch, item.Head, item.Options,
			} {
				if o == nil {
					continue
				}
				if _, marked := kit.ModuleOf(o); !marked {
					kit.SetModule(o, a.module)
				}
				kit.CheckSame(o)
			}
		}
	}
}

// moduleGate refuses an operation whose module a parent has switched off.
// The module is hidden on every screen; this is what makes it off for
// anything else that calls the API. What the module holds is kept.
func (s *Server) moduleGate(api huma.API) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		id, _ := kit.ModuleOf(ctx.Operation())
		if id == "" {
			next(ctx)
			return
		}
		on, err := s.mods.Enabled(ctx.Context(), id)
		if err != nil {
			// The log keeps what really happened, whatever the client is told.
			if audit := kit.AuditOf(ctx.Context()); audit != nil {
				audit.Err = err
			}
			if kit.ClientLeft(ctx.Context(), err) {
				s.log.Debug("module switch lookup canceled by its client", "error", err)
			} else {
				kit.Log(ctx.Context(), s.log).Error("could not read the module switches", "error", err)
			}
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "internal error")
			return
		}
		if !on {
			_ = huma.WriteErr(api, ctx, http.StatusNotFound, "That part of the dashboard is switched off.")
			return
		}
		next(ctx)
	}
}
