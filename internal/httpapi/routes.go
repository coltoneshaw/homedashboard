package httpapi

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/modules"
)

// moduleKey is where an operation's owning module sits in its metadata, and
// moduleExtension is the same fact in the OpenAPI document.
const (
	moduleKey       = "module"
	moduleExtension = "x-module"
)

// area is one group of endpoints and the module it belongs to. An area's
// operations live in its own routes_<area>.go.
type area struct {
	// module is the id of the module in internal/modules that owns the
	// area. Empty for the platform itself: sessions, people, boards and the
	// rest of what every module stands on, which is never switched off.
	module   string
	register func(*Server, huma.API)
}

// areas is every group of endpoints, the platform's first and then one line
// per feature. It is the one list: an area that is not here serves nothing,
// and the module an area names decides whether it answers at all.
func areas() []area {
	return []area{
		// The platform.
		{"", (*Server).registerSystem},
		{"", (*Server).registerSession},
		{"", (*Server).registerSettings},
		{"", (*Server).registerPeople},
		{"", (*Server).registerDevices},
		{"", (*Server).registerTodos},
		{"", (*Server).registerBoards},
		{"", (*Server).registerModules},
		{"", (*Server).registerNotices},
		{"", (*Server).registerThemes},
		{"", (*Server).registerWebhooks},

		// Features, each under the module a parent switches.
		{"chores", (*Server).registerChores},
		{"chores", (*Server).registerRewards},
		{"me", (*Server).registerTasks},
		{"calendar", (*Server).registerCalendar},
		{"calendar", (*Server).registerWeather},
		{"meals", (*Server).registerMeals},
		{"goals", (*Server).registerGoals},
		{"goals", (*Server).registerYear},
		{"today", (*Server).registerToday},
	}
}

// registerAPI wires every typed JSON endpoint, and marks each operation with
// the module that owns it: in its metadata for the gate below, and in the
// OpenAPI document as x-module.
func (s *Server) registerAPI(api huma.API) {
	s.registerAreas(api, areas())
}

// registerAreas registers each area and marks what it added. An operation
// that already says whose it is (ownedBy) keeps that.
func (s *Server) registerAreas(api huma.API, list []area) {
	for _, a := range list {
		a.register(s, api)
		for _, o := range registered(api) {
			if _, marked := o.Metadata[moduleKey]; marked {
				continue
			}
			o.Metadata[moduleKey] = a.module
			if a.module == "" {
				continue
			}
			if o.Extensions == nil {
				o.Extensions = map[string]any{}
			}
			o.Extensions[moduleExtension] = a.module
		}
	}
}

// registered is every operation registered so far.
func registered(api huma.API) []*huma.Operation {
	var out []*huma.Operation
	for _, item := range api.OpenAPI().Paths {
		for _, o := range []*huma.Operation{
			item.Get, item.Put, item.Post, item.Delete, item.Patch, item.Head, item.Options,
		} {
			if o != nil && o.Metadata != nil {
				out = append(out, o)
			}
		}
	}
	return out
}

// moduleGate refuses an operation whose module a parent has switched off.
// The module is hidden on every screen; this is what makes it off for
// anything else that calls the API. What the module holds is kept.
func (s *Server) moduleGate(api huma.API) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		id, _ := ctx.Operation().Metadata[moduleKey].(string)
		if id == "" {
			next(ctx)
			return
		}
		on, err := modules.Enabled(ctx.Context(), s.db, id)
		if err != nil {
			s.log.Error("could not read the module switches", "error", err)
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
