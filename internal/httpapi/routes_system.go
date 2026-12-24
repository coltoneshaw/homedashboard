package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/sse"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// defaultPingEvery is how often the event stream says something so proxies
// that close a quiet connection keep it open. A Server holds its own, so a
// test can shorten it for one server without touching any other.
const defaultPingEvery = 20 * time.Second

// registerSystem wires health and the live event stream
// list.
func (s *Server) registerSystem(api huma.API) {
	huma.Register(api, kit.Op("get-health", http.MethodGet, "/health", "Service health", "System", auth.CapPublic,
		kit.Describe("The build version and whether the database answers. Answers 503 with the same body when a "+
			"dependency is down or the server is shutting down, so a monitor can read the reason."), kit.SameForEveryone()),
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
	if s.draining.Load() {
		out.Status = http.StatusServiceUnavailable
		out.Body.Status = "draining"
		return out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		kit.Log(ctx, s.log).Warn("health: database ping failed", "error", err)
		out.Status = http.StatusServiceUnavailable
		out.Body.Status = "degraded"
		out.Body.Database = "unreachable"
	}
	return out, nil
}

// readerNow is who reads an open stream at this moment, for an event only
// some readers are told. It is decided per event, by whoever is signed in on
// the screen now and not by who opened the stream, so a parent who signs out
// or idles out, or a kid who signs in over them, gets no more of them on a
// connection the web has not reopened yet. A token keeps its scope. It costs
// one lookup per such event per connection, and nothing is touched. When the
// lookup fails the reader is nobody.
func (s *Server) readerNow(ctx context.Context, opened auth.Identity) store.NoticeReader {
	p, err := s.auth.Standing(ctx, opened)
	if err != nil {
		s.log.Warn("stream: could not tell who is reading", "error", err)
		return store.NoticeReader{}
	}
	return p.NoticeReader()
}

// eventSeen is whether the stream sends an event to its reader now. It asks
// store.NoticeReader, the one rule of who reads a notice: an event for
// parents or for named people is not sent, in whole, to anyone it is not for.
func (s *Server) eventSeen(ctx context.Context, opened auth.Identity, e *events.Event) bool {
	switch {
	case e.People != nil:
		return s.readerNow(ctx, opened).SeesAudience(store.AudiencePeople, e.People)
	case e.Parents:
		return s.readerNow(ctx, opened).SeesAudience(store.AudienceParents, nil)
	}
	return true
}

// streamEvents holds one browser's event stream open. It says nothing about
// what changed beyond the topics, so nothing private crosses the stream: each
// client refetches with its own permissions.
func (s *Server) streamEvents(ctx context.Context, _ *struct{}, send sse.Sender) {
	opened := auth.IdentityFrom(ctx)
	changes, cancel := s.bus.Subscribe()
	defer cancel()

	if send.Data(wire.LiveHello{Version: s.version}) != nil {
		return
	}
	ping := time.NewTicker(s.pingEvery)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.streamsEnd:
			return
		case e, open := <-changes:
			if !open {
				// The bus dropped this stream for falling behind. Ending the
				// response makes the browser reconnect and refetch everything.
				return
			}
			if !s.eventSeen(ctx, opened, &e) {
				continue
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
