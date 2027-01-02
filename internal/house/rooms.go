package house

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What a refused room clean says.
const (
	notTheirRooms = "Choose from the vacuum's rooms."
	noRoomClean   = "This vacuum cannot clean rooms."
	unmatched     = "Match the vacuum's rooms to areas in Home Assistant first."
	notAnArea     = "Choose from the house's areas."
	notACamera    = "Choose from the house's cameras."
	anotherMap    = "That camera is another vacuum's map."
)

// registerRooms is a vacuum's rooms: cleaning some of them, and a parent
// choosing which they are.
func (s *Service) registerRooms(api huma.API, toldBack string, tells func(*huma.Operation)) {
	huma.Register(api, kit.Op("clean-house-vacuum", http.MethodPost, "/house/vacuums/{id}/clean", "Clean some rooms with a vacuum", "House",
		auth.CapWall, tells, kit.Describe(toldBack+" Every room is one of the vacuum's `rooms`, and anything else is refused with 409 "+
			"and nothing sent. 409 too when Home Assistant cannot match the rooms to the vacuum's own map. Its state is read from Home "+
			"Assistant right after, and `cleaningRooms` is what was asked until it stops cleaning.")), s.clean)
	huma.Register(api, kit.Op("get-house-vacuum-rooms", http.MethodGet, "/house/vacuums/{id}/rooms", "Read which rooms a vacuum cleans", "House",
		auth.CapParent, kit.Describe("Every area of the house, and whether the vacuum cleans it. A parent only. 404 for a thing that is not a vacuum.")),
		s.rooms)
	huma.Register(api, kit.Op("set-house-vacuum-rooms", http.MethodPut, "/house/vacuums/{id}/rooms", "Choose which rooms a vacuum cleans", "House",
		auth.CapParent, tells, kit.Describe("Replaces the rooms the vacuum cleans among the areas Home Assistant has now, and answers as the GET "+
			"does. A room in an area Home Assistant has taken away stays chosen and is back when the area is. A parent only. 409 when the "+
			"vacuum cannot clean rooms and some are sent, or a room is not an area of the house. 404 for a thing that is not a vacuum.")),
		s.setRooms)
	huma.Register(api, kit.Op("set-house-vacuum-map", http.MethodPut, "/house/vacuums/{id}/map", "Pick the camera that is a vacuum's map", "House",
		auth.CapParent, tells, kit.Describe("Picks one of the house's cameras as the vacuum's map, and answers as GET /house/vacuums/{id}/rooms "+
			"does. The camera then leaves `cameras` for everyone and is served only as the map, under the vacuum's rule. A Home Assistant "+
			"read never changes the pick. A parent only. 409 for a camera that is not in the house or is another vacuum's map. 404 for a "+
			"thing that is not a vacuum.")), s.setMap)
	huma.Register(api, kit.Op("clear-house-vacuum-map", http.MethodDelete, "/house/vacuums/{id}/map", "Take away a vacuum's map", "House",
		auth.CapParent, tells, kit.Describe("The vacuum has no map, and its camera is a camera again. Answers as GET /house/vacuums/{id}/rooms "+
			"does. A parent only. 404 for a thing that is not a vacuum.")), s.clearMap)
}

type setMapInput struct {
	ThingPath
	Body wire.HouseVacuumMapInput
}

func (s *Service) setMap(ctx context.Context, in *setMapInput) (*roomsOutput, error) {
	d, err := s.vacuumNamed(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	camera, err := getDevice(ctx, s.deps.DB, in.Body.CameraID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && camera.Kind != kindCamera) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse(notACamera))
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	d, err = setMap(ctx, s.deps.DB, d.Key, &camera.Key, s.deps.Clock.Now())
	if errors.Is(err, store.ErrConflict) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse(anotherMap))
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	s.record(ctx, "map", "Picked "+camera.Name+" as the map of "+d.Name, "", nil)
	return s.roomsOf(ctx, d)
}

func (s *Service) clearMap(ctx context.Context, in *roomsInput) (*roomsOutput, error) {
	d, err := s.vacuumNamed(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if d, err = setMap(ctx, s.deps.DB, d.Key, nil, s.deps.Clock.Now()); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	s.record(ctx, "map", "Took away the map of "+d.Name, "", nil)
	return s.roomsOf(ctx, d)
}

type cleanInput struct {
	ThingPath
	Body wire.HouseVacuumClean
}

type roomsInput struct{ ThingPath }

type setRoomsInput struct {
	ThingPath
	Body wire.HouseVacuumRoomsInput
}

type roomsOutput struct{ Body wire.HouseVacuumRooms }

func (s *Service) clean(ctx context.Context, in *cleanInput) (*houseOutput, error) {
	ticks, err := listTicks(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.change(ctx, in.ID, kindVacuum, func(d device) (step, error) {
		if !d.CanCleanRooms {
			return step{}, kit.Refuse(noRoomClean)
		}
		names := make([]string, 0, len(in.Body.RoomIDs))
		for _, id := range in.Body.RoomIDs {
			i := slices.IndexFunc(ticks, func(t tick) bool { return t.VacuumKey == d.Key && t.AreaKey == id })
			if i < 0 {
				return step{}, kit.Refuse(notTheirRooms)
			}
			names = append(names, ticks[i].Name)
		}
		state, on := "cleaning", true
		return step{
			calls: []call{{"vacuum", "clean_area", map[string]any{"entity_id": d.Key, "cleaning_area_id": in.Body.RoomIDs}}},
			set:   map[string]change{d.Key: {State: &state, IsOn: &on, SetsAsked: true, Asked: names}},
			title: "Sent " + d.Name + " to clean " + listed(names),
			own:   true, reread: true, unmatched: unmatched,
		}, nil
	})
}

// listed is names as a sentence says them: "Kitchen, Hall and Living room".
func listed(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

func (s *Service) rooms(ctx context.Context, in *roomsInput) (*roomsOutput, error) {
	d, err := s.vacuumNamed(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.roomsOf(ctx, d)
}

func (s *Service) setRooms(ctx context.Context, in *setRoomsInput) (*roomsOutput, error) {
	d, err := s.vacuumNamed(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if !d.CanCleanRooms && len(in.Body.RoomIDs) > 0 {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse(noRoomClean))
	}
	areas, err := listAreas(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	keys := make([]string, 0, len(in.Body.RoomIDs))
	for _, id := range in.Body.RoomIDs {
		if !slices.ContainsFunc(areas, func(a area) bool { return a.Key == id }) {
			return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse(notAnArea))
		}
		keys = append(keys, id)
	}
	if err := setTicks(ctx, s.deps.DB, d.Key, keys); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	s.record(ctx, "rooms", "Chose the rooms "+d.Name+" cleans", "", nil)
	return s.roomsOf(ctx, d)
}

// vacuumNamed is the vacuum a parent's request names, or not found.
func (s *Service) vacuumNamed(ctx context.Context, key string) (device, error) {
	d, err := getDevice(ctx, s.deps.DB, key)
	if err == nil && d.Kind != kindVacuum {
		err = store.ErrNotFound
	}
	return d, err
}

// roomsOf is every area of the house and whether the vacuum cleans it, and
// the cameras a parent may pick as its map.
func (s *Service) roomsOf(ctx context.Context, d device) (*roomsOutput, error) {
	areas, err := listAreas(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	ticks, err := listTicks(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := wire.HouseVacuumRooms{CanCleanRooms: d.CanCleanRooms, Rooms: make([]wire.HouseVacuumRoomChoice, 0, len(areas))}
	for _, a := range areas {
		ticked := slices.ContainsFunc(ticks, func(t tick) bool { return t.VacuumKey == d.Key && t.AreaKey == a.Key })
		out.Rooms = append(out.Rooms, wire.HouseVacuumRoomChoice{ID: a.Key, Name: a.Name, IsCleaned: ticked})
	}
	things, err := listDevices(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	picked, err := listMaps(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out.Cameras = []wire.HouseVacuumMapChoice{}
	for i := range things {
		c := &things[i]
		if c.Kind != kindCamera {
			continue
		}
		if whose, ok := picked[c.Key]; ok && whose != d.Key {
			continue
		}
		out.Cameras = append(out.Cameras, wire.HouseVacuumMapChoice{ID: c.Key, Name: c.Name, IsMap: d.MapCamera != nil && *d.MapCamera == c.Key})
	}
	return &roomsOutput{Body: out}, nil
}
