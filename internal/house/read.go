package house

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

type houseOutput struct{ Body wire.House }

func (s *Service) registerRead(api huma.API) {
	huma.Register(api, kit.Op("get-house", http.MethodGet, "/house", "The house", "House", auth.CapWall,
		kit.Describe("The lights with their rooms, the scenes, speakers and cameras, the doors, the garage, the heating, the laundry and the bins, "+
			"as Home Assistant last said them (read every 5 minutes, every minute while a House screen is open). Before it has been "+
			"read `isConnected` is false and every list is empty: that is an answer, not a refusal. `needsPin` on a thing says "+
			"changing it asks for a parent's PIN; a parent chooses. Nothing here is an address: no camera's, and not Home Assistant's.")),
		s.read)
}

func (s *Service) read(ctx context.Context, _ *struct{}) (*houseOutput, error) {
	kit.Watching(s.deps, Key)
	things, err := listDevices(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &houseOutput{Body: houseOf(things)}, nil
}

// houseOf is the house the screens draw, from its devices.
func houseOf(things []device) wire.House {
	h := wire.House{
		IsConnected: len(things) > 0,
		Lights:      []wire.HouseLight{}, Scenes: []wire.HouseScene{}, Speakers: []wire.HouseSpeaker{}, Cameras: []wire.HouseCamera{},
		Signals: wire.HouseSignals{Doors: []wire.HouseDoor{}},
	}
	for i := range things {
		d := &things[i]
		switch d.Kind {
		case kindLight:
			h.Lights = append(h.Lights, wire.HouseLight{
				ID: d.Key, Name: d.Name, Room: deref(d.RoomName), RoomID: deref(d.RoomKey), IsOn: d.IsOn, NeedsPin: d.NeedsPin,
			})
			if d.IsOn {
				h.Signals.LightsLeftOn++
			}
		case kindScene:
			h.Scenes = append(h.Scenes, wire.HouseScene{ID: d.Key, Name: d.Name, NeedsPin: d.NeedsPin})
		case kindSpeaker:
			h.Speakers = append(h.Speakers, wire.HouseSpeaker{
				ID: d.Key, Name: d.Name, Room: deref(d.RoomName), IsPlaying: d.IsOn, Track: deref(d.Track), Artist: deref(d.Artist),
				Volume: derefInt(d.Level), NeedsPin: d.NeedsPin,
			})
		case kindCamera:
			h.Cameras = append(h.Cameras, wire.HouseCamera{ID: d.Key, Name: d.Name})
		case kindLock:
			h.Signals.Doors = append(h.Signals.Doors, wire.HouseDoor{ID: d.Key, Name: d.Name, IsLocked: d.IsOn, NeedsPin: d.NeedsPin})
		case kindGarage:
			if h.Signals.Garage == nil {
				h.Signals.Garage = &wire.HouseGarage{ID: d.Key, IsOpen: d.IsOn, NeedsPin: d.NeedsPin}
			}
		case kindWasher:
			h.Laundry.IsWasherWaiting = d.IsOn
		case kindDryer:
			h.Laundry.IsDryerRunning = d.IsOn
			h.Laundry.MinutesLeft = d.Level
		case kindBins:
			h.Bins.AreOut = d.IsOn
		case kindClimate:
			if h.Signals.Thermostat == nil {
				h.Signals.Thermostat = &wire.HouseThermostat{
					ID: d.Key, Current: derefInt(d.Inside), Target: derefInt(d.Level), NeedsPin: d.NeedsPin,
				}
			}
		}
	}
	return h
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefInt(n *int) int {
	if n == nil {
		return 0
	}
	return *n
}
