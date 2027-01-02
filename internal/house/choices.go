package house

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

type thingsOutput struct{ Body wire.HouseThingList }

func (s *Service) registerThings(api huma.API) {
	huma.Register(api, kit.Op("list-house-things", http.MethodGet, "/house/things", "The things that can ask for the PIN", "House",
		auth.CapParent, kit.Describe("Every light, scene, speaker, door lock, vacuum, switch, the garage and the thermostat with whether changing it asks for a "+
			"parent's PIN, for Admin. Things Home Assistant has stopped saying are listed too (`isGone`): their choice is kept for when they return. "+
			"A parent only. Choose with `PUT /house/things/{id}`. No address.")), s.things)
}

func (s *Service) things(ctx context.Context, _ *struct{}) (*thingsOutput, error) {
	all, err := listSettable(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := wire.HouseThingList{Things: make([]wire.HouseThing, 0, len(all))}
	for i := range all {
		d := &all[i]
		out.Things = append(out.Things, wire.HouseThing{
			ID: d.Key, Name: d.Name, Kind: d.Kind, Room: deref(d.RoomName), NeedsPin: d.NeedsPin, IsGone: d.IsGone,
		})
	}
	return &thingsOutput{Body: out}, nil
}
