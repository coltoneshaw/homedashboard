package httpapi

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// socketGate refuses a request to a websocket route (kit.Socket) that could
// never be let in, before authenticate reads a token or a cookie
// (docs/house-link.md sections 1 and 2). It is the one place a limit on a
// socket's way in would go.
//
// 404 when the module is off or the route is not there just now, so a house
// that never chose the link shows no route. 400 for any query string, empty
// or not, so a token is never in an address a log could keep. 403 for a
// Cookie or an Origin: a socket is for a client that is not a browser. A
// wrong or missing bearer is then authenticate's plain 401, before the
// upgrade, and nothing of the header is logged.
func (s *Server) socketGate(api huma.API) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		open, marked := kit.SocketOpen(ctx.Operation())
		if !marked {
			next(ctx)
			return
		}
		there, err := s.socketThere(ctx, open)
		if err != nil {
			if audit := kit.AuditOf(ctx.Context()); audit != nil {
				audit.Err = err
			}
			if kit.ClientLeft(ctx.Context(), err) {
				s.log.Debug("socket route lookup canceled by its client", "error", err)
			} else {
				kit.Log(ctx.Context(), s.log).Error("could not say whether a socket route is there", "error", err)
			}
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "internal error")
			return
		}
		if !there {
			_ = huma.WriteErr(api, ctx, http.StatusNotFound, "Not found.")
			return
		}
		if u := ctx.URL(); u.RawQuery != "" || u.ForceQuery {
			_ = huma.WriteErr(api, ctx, http.StatusBadRequest, "This address takes no query string.")
			return
		}
		if ctx.Header("Cookie") != "" || ctx.Header("Origin") != "" {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "This is not for a browser.")
			return
		}
		next(ctx)
	}
}

// socketThere says whether a socket's module is on and its route is there.
func (s *Server) socketThere(ctx huma.Context, open kit.Open) (bool, error) {
	if id, _ := kit.ModuleOf(ctx.Operation()); id != "" {
		on, err := s.mods.Enabled(ctx.Context(), id)
		if err != nil || !on {
			return false, err
		}
	}
	return open(ctx.Context())
}
