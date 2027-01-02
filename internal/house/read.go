package house

import (
	"context"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

type houseOutput struct{ Body wire.House }

func (s *Service) registerRead(api huma.API) {
	huma.Register(api, kit.Op("get-house", http.MethodGet, "/house", "The house", "House", auth.CapWall,
		kit.Describe("The lights with their rooms, the scenes, speakers and cameras, the doors, the garage, the heating, the laundry, the bins and the vacuums, "+
			"as Home Assistant last said them (read every 5 minutes, every minute while a House screen is open). `isConnected` says whether Home Assistant is connected now; when it is not, the lists are what an earlier read kept, "+
			"and empty before the first: that is an answer, not a refusal. `needsPin` on a thing says "+
			"changing it asks for a parent's PIN; a parent chooses. Nothing here is an address: no camera's, and not Home Assistant's.")),
		s.read)
	s.registerPicture(api)
	s.registerThings(api)
}

func (s *Service) read(ctx context.Context, _ *struct{}) (*houseOutput, error) {
	kit.Watching(s.deps, Key)
	return s.house(ctx)
}

// house is the house as it reads now for whoever asked: every part their
// rules let them see, and no part of the rest.
func (s *Service) house(ctx context.Context) (*houseOutput, error) {
	things, err := listDevices(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	shown := slices.DeleteFunc(slices.Clone(things), func(d device) bool { return !sight.Can(true, partOf(d.Kind), thingAll) })
	ticks, err := listTicks(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	h := houseOf(shown, ticks)
	states, err := kit.IntegrationStates(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// Whether Home Assistant answers now, not whether rows were kept: devices
	// from an earlier sync still list when it does not.
	h.IsConnected = states[Key] == kit.IntegrationConnected
	h.IsMoreForParents = sight.Kept()
	return &houseOutput{Body: h}, nil
}

// houseOf is the house the screens draw, from its devices and the rooms a
// parent ticked for each vacuum.
func houseOf(things []device, ticks []tick) wire.House {
	h := wire.House{
		Lights: []wire.HouseLight{}, Scenes: []wire.HouseScene{}, Speakers: []wire.HouseSpeaker{}, Cameras: []wire.HouseCamera{}, Vacuums: []wire.HouseVacuum{},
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
		case kindVacuum:
			h.Vacuums = append(h.Vacuums, vacuumOf(d, ticks))
		case kindLock:
			h.Signals.Doors = append(h.Signals.Doors, wire.HouseDoor{ID: d.Key, Name: d.Name, IsLocked: d.IsOn, NeedsPin: d.NeedsPin})
		case kindGarage:
			if h.Signals.Garage == nil {
				h.Signals.Garage = &wire.HouseGarage{ID: d.Key, IsOpen: d.IsOn, NeedsPin: d.NeedsPin}
			}
		case kindWasher:
			laundry(&h).IsWasherWaiting = d.IsOn
		case kindDryer:
			laundry(&h).IsDryerRunning = d.IsOn
			laundry(&h).MinutesLeft = d.Level
		case kindBins:
			h.Bins = &wire.HouseBins{AreOut: d.IsOn}
		case kindClimate:
			if h.Signals.Thermostat == nil {
				h.Signals.Thermostat = &wire.HouseThermostat{
					ID: d.Key, Current: derefInt(d.Inside), Target: derefInt(d.Level), Min: derefInt(d.Low), Max: derefInt(d.High),
					NeedsPin: d.NeedsPin,
				}
			}
		}
	}
	return h
}

// laundry is the house's laundry, made when its first sensor is read.
func laundry(h *wire.House) *wire.HouseLaundry {
	if h.Laundry == nil {
		h.Laundry = &wire.HouseLaundry{}
	}
	return h.Laundry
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

// vacuumOf is a vacuum as the screens draw it: its rooms only when it cleans
// rooms, and the rooms last asked only while it cleans or is paused.
func vacuumOf(d *device, ticks []tick) wire.HouseVacuum {
	v := wire.HouseVacuum{ID: d.Key, Name: d.Name, State: deref(d.State), BatteryPercent: d.Level, NeedsPin: d.NeedsPin}
	if d.CanCleanRooms {
		for _, t := range ticks {
			if t.VacuumKey == d.Key {
				v.Rooms = append(v.Rooms, wire.HouseVacuumRoom{ID: t.AreaKey, Name: t.Name})
			}
		}
	}
	if v.State == "cleaning" || v.State == "paused" {
		v.CleaningRooms = d.AskedRooms
	}
	return v
}
