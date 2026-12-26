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

func (s *Server) registerAway(api huma.API) {
	huma.Register(api, kit.Op("get-away", http.MethodGet, "/away", "Whether the household is away", "Session",
		auth.CapWall,
		kit.Describe("A wall is told only `away`. Any other reader is told since when, and a parent who turned it on.")),
		s.getAway)

	huma.Register(api, kit.Op("put-away", http.MethodPut, "/away", "Turn away mode on or off", "Session",
		auth.CapParent, kit.NeedsPIN(),
		kit.Describe("A parent only. Turning it off takes a PIN typed for this write, or the household sign-in: a "+
			"parent already signed in on the screen is not enough. A change signs everyone out on every wall. Asking "+
			"for what already holds changes neither `since` nor `by`, and signs out only the wall that asked. Read "+
			"`GET /session` after it: the PIN it took leaves nobody signed in on a wall."),
		kit.Tells("away.changed", "session")),
		s.putAway)
}

type awayInput struct {
	Body wire.AwaySet
}

type awayOutput struct {
	Body wire.Away
}

func (s *Server) getAway(ctx context.Context, _ *struct{}) (*awayOutput, error) {
	away, err := s.db.AwayGet(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &awayOutput{Body: toWireAway(ctx, away)}, nil
}

func (s *Server) putAway(ctx context.Context, in *awayInput) (*awayOutput, error) {
	turn := "on"
	if !in.Body.Away {
		turn = "off"
	}
	kit.AddFact(ctx, kit.Fact{Label: "away", Value: turn})
	if !in.Body.Away {
		// Off lets whoever is at the wall in, so a session left open is not
		// enough.
		if err := kit.RequirePIN(ctx, kit.EveryTime); err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
	}
	id := auth.IdentityFrom(ctx)
	p := store.AwayParams{Away: in.Body.Away, ByID: id.Principal.PersonID}
	if id.Device != nil {
		p.DeviceID = id.Device.ID
	}
	away, err := s.db.AwaySet(ctx, p)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &awayOutput{Body: toWireAway(ctx, away)}, nil
}

// toWireAway is away mode as this reader may know it: a wall learns only that
// it is on, whoever is signed in there, and only a parent learns who did it.
func toWireAway(ctx context.Context, a store.Away) wire.Away {
	id := auth.IdentityFrom(ctx)
	out := wire.Away{Away: a.On()}
	if kit.AwayWall(ctx) || (id.Device != nil && id.Device.Kind == wallKind) {
		return out
	}
	out.Since = a.Since
	if id.Principal.Parent() && a.ByID != nil && a.ByName != nil {
		out.By = &wire.AwayBy{PersonID: *a.ByID, Name: *a.ByName}
	}
	return out
}
