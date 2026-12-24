package house

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What a refused change says.
const (
	notSetUp    = "Home Assistant is not set up yet."
	noAnswer    = "Home Assistant did not answer."
	turnedAway  = "Home Assistant turned the token away."
	noGarage    = "This house has no garage."
	noThermo    = "This house has no thermostat."
	nothingSent = "Say what to change."
)

// Routes are the module's endpoints. Any enrolled screen reads and changes
// the house; a change to a thing a parent marked asks for their PIN (pin.go).
func (s *Service) Routes(api huma.API) {
	s.registerRead(api)
	const (
		toldBack = "Answers the house as the GET does. Goes to Home Assistant first and changes what the screens read only when it " +
			"took: 409 when Home Assistant is not set up, did not answer or turned the token away, with nothing changed. " +
			"403 `parent_needed` when the thing is marked `needsPin` and no parent's PIN stands behind the write (a parent signed in at " +
			"an enrolled screen, or a parent's PIN in X-Parent-Pin). 404 for a thing that is not in the house."
	)
	tells := kit.Tells(eventChanged, ID)
	huma.Register(api, kit.Op("set-house-light", http.MethodPut, "/house/lights/{id}", "Turn a light on or off", "House", auth.CapWall,
		tells, kit.Describe(toldBack)), s.light)
	huma.Register(api, kit.Op("set-house-room-lights", http.MethodPut, "/house/rooms/{id}/lights", "Turn a room's lights on or off", "House",
		auth.CapWall, tells, kit.Describe(toldBack+" It asks for the PIN when any light in the room does.")), s.room)
	huma.Register(api, kit.Op("run-house-scene", http.MethodPost, "/house/scenes/{id}/run", "Run a scene", "House", auth.CapWall,
		tells, kit.Describe(toldBack+" What a scene sets is read from Home Assistant right after, not guessed.")), s.scene)
	huma.Register(api, kit.Op("set-house-speaker", http.MethodPut, "/house/speakers/{id}", "Play, pause or set a speaker's volume", "House",
		auth.CapWall, tells, kit.Describe(toldBack+" 422 when neither `isPlaying` nor `volume` is sent.")), s.speaker)
	huma.Register(api, kit.Op("set-house-door", http.MethodPut, "/house/doors/{id}", "Lock or unlock a door", "House", auth.CapWall,
		tells, kit.Describe(toldBack)), s.door)
	huma.Register(api, kit.Op("set-house-garage", http.MethodPut, "/house/garage", "Open or close the garage", "House", auth.CapWall,
		tells, kit.Describe(toldBack+" 404 when the house has no garage.")), s.garage)
	huma.Register(api, kit.Op("set-house-thermostat", http.MethodPut, "/house/thermostat", "Set the heating", "House", auth.CapWall,
		tells, kit.Describe(toldBack+" 404 when the house has no thermostat.")), s.thermostat)
	huma.Register(api, kit.Op("set-house-thing-pin", http.MethodPut, "/house/things/{id}", "Choose whether a thing asks for the PIN", "House",
		auth.CapParent, tells, kit.Describe("Sets `needsPin` on a light, scene, speaker, door, the garage or the thermostat. "+
			"A parent only. 404 for a thing that is not in the house, and for a camera or a sensor. Clearing it on a door, the garage or the thermostat takes a parent's PIN on the write itself every time, a parent signed in or not (403 `parent_needed`). A thing a sync finds new starts as its kind "+
			"usually is (scenes, doors, the garage and the heating ask; lights and speakers do not), and a sync never changes it.")), s.thingPin)
}

// ThingPath is the address of one thing in the house.
type ThingPath struct {
	ID string `path:"id" minLength:"3" maxLength:"120" doc:"Home Assistant's name for it, such as light.kitchen_ceiling."`
}

// RoomPath is the address of one room.
type RoomPath struct {
	ID string `path:"id" minLength:"1" maxLength:"80" doc:"The room's address, from a light's roomId."`
}

type lightInput struct {
	ThingPath
	Body wire.HouseSwitch
}

type roomInput struct {
	RoomPath
	Body wire.HouseSwitch
}

type speakerInput struct {
	ThingPath
	Body wire.HouseSpeakerInput
}

type doorInput struct {
	ThingPath
	Body wire.HouseLockInput
}

type garageInput struct{ Body wire.HouseGarageInput }

type thermostatInput struct{ Body wire.HouseThermostatInput }

type pinInput struct {
	ThingPath
	Body wire.HouseThingInput
}

type sceneInput struct{ ThingPath }

func (s *Service) light(ctx context.Context, in *lightInput) (*houseOutput, error) {
	return s.change(ctx, in.ID, kindLight, func(d device) (step, error) {
		service := "turn_off"
		if in.Body.IsOn {
			service = "turn_on"
		}
		return step{
			calls: []call{{"light", service, map[string]any{"entity_id": d.Key}}},
			set:   map[string]change{d.Key: {IsOn: &in.Body.IsOn}},
		}, nil
	})
}

func (s *Service) room(ctx context.Context, in *roomInput) (*houseOutput, error) {
	lights, err := lightsIn(ctx, s.deps.DB, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	service := "turn_off"
	if in.Body.IsOn {
		service = "turn_on"
	}
	keys := make([]string, 0, len(lights))
	set := make(map[string]change, len(lights))
	for i := range lights {
		keys = append(keys, lights[i].Key)
		set[lights[i].Key] = change{IsOn: &in.Body.IsOn}
	}
	return s.apply(ctx, lights, step{calls: []call{{"light", service, map[string]any{"entity_id": keys}}}, set: set})
}

func (s *Service) scene(ctx context.Context, in *sceneInput) (*houseOutput, error) {
	out, err := s.change(ctx, in.ID, kindScene, func(d device) (step, error) {
		return step{calls: []call{{"scene", "turn_on", map[string]any{"entity_id": d.Key}}}, reread: true}, nil
	})
	return out, err
}

func (s *Service) speaker(ctx context.Context, in *speakerInput) (*houseOutput, error) {
	if in.Body.IsPlaying == nil && in.Body.Volume == nil {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid(nothingSent))
	}
	return s.change(ctx, in.ID, kindSpeaker, func(d device) (step, error) {
		var st step
		c := change{IsOn: in.Body.IsPlaying, Level: in.Body.Volume}
		if in.Body.IsPlaying != nil {
			service := "media_pause"
			if *in.Body.IsPlaying {
				service = "media_play"
			}
			st.calls = append(st.calls, call{"media_player", service, map[string]any{"entity_id": d.Key}})
		}
		if in.Body.Volume != nil {
			st.calls = append(st.calls, call{
				"media_player", "volume_set",
				map[string]any{"entity_id": d.Key, "volume_level": float64(*in.Body.Volume) / 100},
			})
		}
		st.set = map[string]change{d.Key: c}
		return st, nil
	})
}

func (s *Service) door(ctx context.Context, in *doorInput) (*houseOutput, error) {
	return s.change(ctx, in.ID, kindLock, func(d device) (step, error) {
		service, title := "unlock", "Unlocked "
		if in.Body.IsLocked {
			service, title = "lock", "Locked "
		}
		return step{
			calls: []call{{"lock", service, map[string]any{"entity_id": d.Key}}},
			set:   map[string]change{d.Key: {IsOn: &in.Body.IsLocked}},
			log:   title + d.Name,
		}, nil
	})
}

func (s *Service) garage(ctx context.Context, in *garageInput) (*houseOutput, error) {
	return s.only(ctx, kindGarage, noGarage, func(d device) (step, error) {
		service, title := "close_cover", "Closed the garage"
		if in.Body.IsOpen {
			service, title = "open_cover", "Opened the garage"
		}
		return step{
			calls: []call{{"cover", service, map[string]any{"entity_id": d.Key}}},
			set:   map[string]change{d.Key: {IsOn: &in.Body.IsOpen}},
			log:   title,
		}, nil
	})
}

func (s *Service) thermostat(ctx context.Context, in *thermostatInput) (*houseOutput, error) {
	return s.only(ctx, kindClimate, noThermo, func(d device) (step, error) {
		return step{
			calls: []call{{"climate", "set_temperature", map[string]any{"entity_id": d.Key, "temperature": in.Body.Target}}},
			set:   map[string]change{d.Key: {Level: &in.Body.Target}},
			log:   "Set the heat to " + strconv.Itoa(in.Body.Target),
		}, nil
	})
}

func (s *Service) thingPin(ctx context.Context, in *pinInput) (*houseOutput, error) {
	d, err := getDevice(ctx, s.deps.DB, in.ID)
	if err == nil && !settable(d.Kind) {
		err = store.ErrNotFound
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if err := askEveryTime(ctx, d, in.Body.NeedsPin); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	_, err = setNeedsPin(ctx, s.deps.DB, in.ID, in.Body.NeedsPin, s.deps.Clock.Now())
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.house(ctx)
}

// call is one Home Assistant service.
type call struct {
	domain, service string
	data            map[string]any
}

// step is what a change does: the calls to Home Assistant, what the screens
// read once they took, the line for the person's log, and whether the house
// is read again because the change reaches more than it names.
type step struct {
	calls  []call
	set    map[string]change
	log    string
	reread bool
}

// change is a write to the one thing named by key, of a kind.
func (s *Service) change(ctx context.Context, key, kind string, plan func(device) (step, error)) (*houseOutput, error) {
	d, err := getDevice(ctx, s.deps.DB, key)
	if err != nil || d.Kind != kind {
		if err == nil {
			err = store.ErrNotFound
		}
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	st, err := plan(d)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.apply(ctx, []device{d}, st)
}

// only is a change to the house's one thing of a kind: the garage, the
// heating.
func (s *Service) only(ctx context.Context, kind, missing string, plan func(device) (step, error)) (*houseOutput, error) {
	all, err := listDevices(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	for i := range all {
		d := all[i]
		if d.Kind != kind {
			continue
		}
		st, err := plan(d)
		if err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
		return s.apply(ctx, []device{d}, st)
	}
	return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse(missing))
}

// apply asks for the PIN where a thing wants one, makes the calls to Home
// Assistant, and only when they all took keeps the change here. Two changes
// to one thing leave the last one to reach Home Assistant, because each keeps
// its row in the same transaction that numbers it.
func (s *Service) apply(ctx context.Context, things []device, st step) (*houseOutput, error) {
	if err := askParent(ctx, things...); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	h, err := s.connect(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, s.refusal(ctx, err))
	}
	for _, c := range st.calls {
		if err := h.do(ctx, c.domain, c.service, c.data); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, s.refusal(ctx, err))
		}
	}
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		gen, err := nextChange(ctx, tx)
		if err != nil {
			return err
		}
		for key, c := range st.set {
			// A thing a sync took away while the call ran is no longer here.
			if _, err := applyChange(ctx, tx, key, c, gen, s.deps.Clock.Now()); err != nil && !errors.Is(err, store.ErrNotFound) {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if st.reread {
		if err := kit.Sync(ctx, s.deps, Key, kit.CauseManual); err != nil {
			kit.Log(ctx, s.deps.Log).WarnContext(ctx, "house: read after a scene failed", "why", why(err))
		}
	}
	if st.log != "" {
		// A change to the house is for the whole family, so a line in the
		// person's log carries no Thing: there is no rule that hides it.
		if id, ok := kit.Actor(ctx); ok {
			kit.Logs(ctx, kit.LogLine{PersonID: id, Kind: "changed", Title: st.log})
		}
	}
	return s.house(ctx)
}

// house is the house as it reads now.
func (s *Service) house(ctx context.Context) (*houseOutput, error) {
	things, err := listDevices(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &houseOutput{Body: houseOf(things)}, nil
}

// refusal is the sentence for an error from Home Assistant, and what the log
// keeps of it: how it failed, never where.
func (s *Service) refusal(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, outside.ErrNotConfigured):
		return kit.Refuse(notSetUp)
	case errors.Is(err, outside.ErrRefused), errors.Is(err, outside.ErrRevoked):
		kit.Log(ctx, s.deps.Log).WarnContext(ctx, "house: home assistant refused the token")
		return kit.Refuse(turnedAway)
	case errors.Is(err, outside.ErrUnreachable):
		kit.Log(ctx, s.deps.Log).WarnContext(ctx, "house: home assistant did not answer", "why", why(err))
		return kit.Refuse(noAnswer)
	}
	return err
}

// why says in a few words how a call failed, for a log line. The error
// itself names the address it called, so it never goes in a log.
func why(err error) string {
	if status := outside.StatusOf(err); status != 0 {
		return "home assistant answered " + strconv.Itoa(status)
	}
	var bad *url.Error
	if errors.As(err, &bad) {
		return "no connection"
	}
	return "failed"
}
