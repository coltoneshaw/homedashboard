package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/sse"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// pingEvery keeps the event stream open through proxies that close a quiet
// connection. A variable so a test can shorten it.
var pingEvery = 20 * time.Second

// registerSystem wires health, the live event stream and the integrations
// list.
func (s *Server) registerSystem(api huma.API) {
	huma.Register(api, kit.Op("get-health", http.MethodGet, "/health", "Service health", "System", auth.CapPublic,
		kit.Describe("The build version and whether the database answers. Answers 503 with the same body when a "+
			"dependency is down, so a monitor can read the reason.")),
		s.getHealth)

	// Three distinct Go types on purpose: huma names an event by the Go type
	// of its data, so two events sharing a type would both go out under
	// whichever name the map happened to yield.
	sse.Register(api, kit.Op("stream-events", http.MethodGet, "/events", "Live changes", "System", auth.CapWall,
		kit.Describe("A server-sent event stream: `hello` on connect, `change` when something changed (the query "+
			"keys to refetch, never the data itself), `ping` every 20 seconds.")),
		map[string]any{
			"hello":  wire.LiveHello{},
			"change": wire.LiveChange{},
			"ping":   wire.LivePing{},
		}, s.streamEvents)

	huma.Register(api, kit.Op("list-integrations", http.MethodGet, "/integrations", "Outside systems and whether each is connected",
		"System", auth.CapWall), s.listIntegrations)
}

type healthOutput struct {
	Status int `json:"-"`
	Body   wire.Health
}

func (s *Server) getHealth(ctx context.Context, _ *struct{}) (*healthOutput, error) {
	out := &healthOutput{
		Status: http.StatusOK,
		Body:   wire.Health{Status: "ok", Version: s.version, Database: "ok"},
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		s.log.Warn("health: database ping failed", "error", err)
		out.Status = http.StatusServiceUnavailable
		out.Body.Status = "degraded"
		out.Body.Database = "unreachable"
	}
	return out, nil
}

// streamEvents holds one browser's event stream open. It says nothing about
// what changed beyond the topics, so nothing private crosses the stream: each
// client refetches with its own permissions.
func (s *Server) streamEvents(ctx context.Context, _ *struct{}, send sse.Sender) {
	changes, cancel := s.bus.Subscribe()
	defer cancel()

	if send.Data(wire.LiveHello{Version: s.version}) != nil {
		return
	}
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case e, open := <-changes:
			if !open {
				// The bus dropped this stream for falling behind. Ending the
				// response makes the browser reconnect and refetch everything.
				return
			}
			topics := e.Topics
			if topics == nil {
				topics = []string{}
			}
			if send.Data(wire.LiveChange{Type: e.Type, Topics: topics}) != nil {
				return
			}
		case <-ping.C:
			if send.Data(wire.LivePing{At: s.clock.Now()}) != nil {
				return
			}
		}
	}
}

type integrationsOutput struct {
	Body wire.IntegrationList
}

func (s *Server) listIntegrations(context.Context, *struct{}) (*integrationsOutput, error) {
	list := home.Integrations()
	out := &integrationsOutput{Body: wire.IntegrationList{Integrations: make([]wire.Integration, 0, len(list))}}
	for _, i := range list {
		out.Body.Integrations = append(out.Body.Integrations, wire.Integration{
			Key: i.Key, Name: i.Name, Connected: i.Connected, Detail: i.Detail,
		})
	}
	return out, nil
}
