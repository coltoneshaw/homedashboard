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
	picked, err := listMaps(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	h := houseOf(shown, ticks, mapsOf(things, picked))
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
// parent ticked for each vacuum. A camera picked as a map is left out of the
// cameras for every reader: it is served only as its vacuum's map.
func houseOf(things []device, ticks []tick, m mapPicks) wire.House {
	h := wire.House{
		Lights: []wire.HouseLight{}, Scenes: []wire.HouseScene{}, Speakers: []wire.HouseSpeaker{}, Cameras: []wire.HouseCamera{}, Vacuums: []wire.HouseVacuum{},
		Switches: []wire.HouseSwitch{}, Sensors: []wire.HouseSensor{},
		Signals: wire.HouseSignals{Doors: []wire.HouseDoor{}},
	}
	for i := range things {
		d := &things[i]
		switch d.Kind {
		case kindLight:
			h.Lights = append(h.Lights, wire.HouseLight{
				ID: d.Key, Name: d.Name, Room: deref(d.RoomName), RoomID: deref(d.RoomKey), IsOn: d.IsOn, NeedsPin: d.NeedsPin,
				IsUnreachable: lost(d),
			})
			if d.IsOn {
				h.Signals.LightsLeftOn++
			}
		case kindSwitch:
			h.Switches = append(h.Switches, wire.HouseSwitch{
				ID: d.Key, Name: d.Name, Room: deref(d.RoomName), RoomID: deref(d.RoomKey), IsOn: d.IsOn, NeedsPin: d.NeedsPin,
				IsUnreachable: lost(d),
			})
		case kindSensor:
			h.Sensors = append(h.Sensors, sensorOfRow(d))
		case kindScene:
			h.Scenes = append(h.Scenes, wire.HouseScene{ID: d.Key, Name: d.Name, NeedsPin: d.NeedsPin})
		case kindSpeaker:
			h.Speakers = append(h.Speakers, wire.HouseSpeaker{
				ID: d.Key, Name: d.Name, Room: deref(d.RoomName), IsPlaying: d.IsOn, Track: deref(d.Track), Artist: deref(d.Artist),
				Volume: derefInt(d.Level), NeedsPin: d.NeedsPin, IsUnreachable: lost(d),
			})
		case kindCamera:
			if m.isMap(d.Key) {
				continue
			}
			h.Cameras = append(h.Cameras, wire.HouseCamera{ID: d.Key, Name: d.Name})
		case kindVacuum:
			h.Vacuums = append(h.Vacuums, vacuumOf(d, ticks, m))
		case kindLock:
			h.Signals.Doors = append(h.Signals.Doors, wire.HouseDoor{ID: d.Key, Name: d.Name, IsLocked: d.IsOn, NeedsPin: d.NeedsPin, IsUnreachable: lost(d)})
		case kindGarage:
			if h.Signals.Garage == nil {
				h.Signals.Garage = &wire.HouseGarage{ID: d.Key, IsOpen: d.IsOn, NeedsPin: d.NeedsPin, IsUnreachable: lost(d)}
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
					NeedsPin: d.NeedsPin, IsUnreachable: lost(d),
				}
			}
		}
	}
	return h
}

// lost says Home Assistant cannot reach a thing that is not a vacuum.
func lost(d *device) bool {
	return d.Kind != kindVacuum && d.State != nil && *d.State == stateUnreachable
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
func vacuumOf(d *device, ticks []tick, m mapPicks) wire.HouseVacuum {
	v := wire.HouseVacuum{ID: d.Key, Name: d.Name, State: deref(d.State), BatteryPercent: d.Level, NeedsPin: d.NeedsPin, HasMap: m.hasMap(d)}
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

// mapPicks is which cameras are vacuums' maps, and which cameras Home Assistant
// has now.
type mapPicks struct {
	// picked is the vacuum's key by the camera it picked, the vacuum gone or
	// not.
	picked map[string]string
	// cameras is every camera the house has now, whoever may see it.
	cameras map[string]bool
}

// mapsOf is the maps of the house's devices, those not gone.
func mapsOf(things []device, picked map[string]string) mapPicks {
	m := mapPicks{picked: picked, cameras: map[string]bool{}}
	for i := range things {
		if things[i].Kind == kindCamera {
			m.cameras[things[i].Key] = true
		}
	}
	return m
}

// isMap says a camera is some vacuum's map.
func (m mapPicks) isMap(camera string) bool {
	_, ok := m.picked[camera]
	return ok
}

// hasMap says a vacuum has a map picked and Home Assistant has its camera.
func (m mapPicks) hasMap(d *device) bool {
	return d.MapCamera != nil && m.cameras[*d.MapCamera]
}

// sensorOfRow is a kept sensor as the wire says it: a reading with its
// unit, or a yes or no answer, and neither when it is unreachable.
func sensorOfRow(d *device) wire.HouseSensor {
	out := wire.HouseSensor{
		ID: d.Key, Name: d.Name, Room: deref(d.RoomName), RoomID: deref(d.RoomKey), What: deref(d.What),
		Value: deref(d.Reading), Unit: deref(d.Unit), IsUnreachable: lost(d),
	}
	if !out.IsUnreachable && d.Reading == nil {
		on := d.IsOn
		out.IsOn = &on
	}
	return out
}
