package house

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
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
	s.registerLink(api)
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
	huma.Register(api, kit.Op("set-house-switch", http.MethodPut, "/house/switches/{id}", "Turn a switch on or off", "House", auth.CapWall,
		tells, kit.Describe(toldBack)), s.switchOne)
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
	huma.Register(api, kit.Op("run-house-vacuum", http.MethodPost, "/house/vacuums/{id}/run", "Start, pause or send home a vacuum", "House",
		auth.CapWall, tells, kit.Describe(toldBack+" Any action is sent in any state, and its state is read from Home Assistant right after.")), s.vacuum)
	huma.Register(api, kit.Op("set-house-thing-pin", http.MethodPut, "/house/things/{id}", "Choose whether a thing asks for the PIN", "House",
		auth.CapParent, tells, kit.Describe("Sets `needsPin` on a light, scene, speaker, door, the garage, the thermostat, a vacuum or a switch. "+
			"A parent only. 404 for a thing that is not in the house, and for a camera or a sensor. Clearing it on a door, the garage or the thermostat takes a parent's PIN on the write itself every time, a parent signed in or not (403 `parent_needed`). A thing a sync finds new starts as its kind "+
			"usually is (scenes, doors, the garage, the heating and switches ask; lights, speakers and vacuums do not), and a sync never changes it.")), s.thingPin)
	s.registerRooms(api, toldBack, tells)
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
	Body wire.HouseOnOff
}

type switchInput struct {
	ThingPath
	Body wire.HouseOnOff
}

type roomInput struct {
	RoomPath
	Body wire.HouseOnOff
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

type vacuumInput struct {
	ThingPath
	Body wire.HouseVacuumRun
}

// vacuumActions is what each action calls, the state it leaves and what the
// log says it did.
var vacuumActions = map[string]struct{ service, state, title string }{
	"start": {"start", "cleaning", "Started %s"},
	"pause": {"pause", "paused", "Paused %s"},
	"home":  {"return_to_base", "returning", "Sent %s home"},
}

func (s *Service) light(ctx context.Context, in *lightInput) (*houseOutput, error) {
	return s.change(ctx, in.ID, kindLight, func(d device) (step, error) {
		service := "turn_off"
		if in.Body.IsOn {
			service = "turn_on"
		}
		return step{
			calls: []call{{"light", service, map[string]any{"entity_id": d.Key}}},
			set:   map[string]change{d.Key: {IsOn: &in.Body.IsOn}},
			title: "Turned " + onOff(in.Body.IsOn) + " " + d.Name + " in " + deref(d.RoomName),
		}, nil
	})
}

// switchOne turns a switch or a helper toggle on or off, through the domain
// it is in.
func (s *Service) switchOne(ctx context.Context, in *switchInput) (*houseOutput, error) {
	return s.change(ctx, in.ID, kindSwitch, func(d device) (step, error) {
		service := "turn_off"
		if in.Body.IsOn {
			service = "turn_on"
		}
		domain, _, _ := strings.Cut(d.Key, ".")
		title := "Turned " + onOff(in.Body.IsOn) + " " + d.Name
		if d.RoomName != nil {
			title += " in " + *d.RoomName
		}
		return step{
			calls: []call{{domain, service, map[string]any{"entity_id": d.Key}}},
			set:   map[string]change{d.Key: {IsOn: &in.Body.IsOn}},
			title: title,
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
	if err := s.sees(ctx, &lights[0]); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.apply(ctx, lights, step{
		calls: []call{{"light", service, map[string]any{"entity_id": keys}}}, set: set,
		title: "Turned " + onOff(in.Body.IsOn) + " the " + deref(lights[0].RoomName) + " lights",
	})
}

func (s *Service) scene(ctx context.Context, in *sceneInput) (*houseOutput, error) {
	out, err := s.change(ctx, in.ID, kindScene, func(d device) (step, error) {
		return step{
			calls: []call{{"scene", "turn_on", map[string]any{"entity_id": d.Key}}}, reread: true,
			title: "Ran the scene " + d.Name, own: true,
		}, nil
	})
	return out, err
}

func (s *Service) vacuum(ctx context.Context, in *vacuumInput) (*houseOutput, error) {
	a, ok := vacuumActions[in.Body.Action]
	if !ok {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("Say start, pause or home."))
	}
	return s.change(ctx, in.ID, kindVacuum, func(d device) (step, error) {
		cleaning := a.state == "cleaning"
		// A whole clean or the way home forgets the rooms last asked; a
		// pause keeps them.
		clears := in.Body.Action != "pause"
		return step{
			calls:  []call{{"vacuum", a.service, map[string]any{"entity_id": d.Key}}},
			set:    map[string]change{d.Key: {State: &a.state, IsOn: &cleaning, SetsAsked: clears}},
			title:  fmt.Sprintf(a.title, d.Name),
			own:    true,
			reread: true,
		}, nil
	})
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
		st.title = "Changed " + d.Name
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
			title: title + d.Name,
			own:   true,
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
			title: title,
			own:   true,
		}, nil
	})
}

func (s *Service) thermostat(ctx context.Context, in *thermostatInput) (*houseOutput, error) {
	return s.only(ctx, kindClimate, noThermo, func(d device) (step, error) {
		if low, high := derefInt(d.Low), derefInt(d.High); in.Body.Target < low || in.Body.Target > high {
			return step{}, kit.Invalid(fmt.Sprintf("Choose a temperature from %d to %d.", low, high))
		}
		return step{
			calls: []call{{"climate", "set_temperature", map[string]any{"entity_id": d.Key, "temperature": in.Body.Target}}},
			set:   map[string]change{d.Key: {Level: &in.Body.Target}},
			title: "Set the heat to " + strconv.Itoa(in.Body.Target),
			own:   true,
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
	title := "Cleared the PIN on " + d.Name
	if in.Body.NeedsPin {
		title = "Set " + d.Name + " to ask for the PIN"
	}
	s.record(ctx, "pin", title, "", nil)
	return s.house(ctx)
}

// call is one Home Assistant service.
type call struct {
	domain, service string
	data            map[string]any
}

// step is what a change does: the calls to Home Assistant, what the screens
// read once they took, what to call it in Admin's Logs (names only), whether
// it is a line in the person's own log too, and whether the house is read
// again because the change reaches more than it names. unmatched, when set,
// is the sentence for a call Home Assistant answers 400, which is how it
// says a request it understood cannot be carried out.
type step struct {
	calls     []call
	set       map[string]change
	title     string
	detail    string
	own       bool
	reread    bool
	unmatched string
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
	if err := s.sees(ctx, &d); err != nil {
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
		if err := s.sees(ctx, &d); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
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
		return nil, kit.Fail(ctx, s.deps.Log, s.refuse(ctx, st, err))
	}
	for _, c := range st.calls {
		if err := h.do(ctx, c.domain, c.service, c.data); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, s.refuse(ctx, st, err))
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
	s.record(ctx, "change", st.title, st.detail, nil)
	if st.reread && s.mayReread() {
		if err := kit.Sync(ctx, s.deps, Key, kit.CauseManual); err != nil {
			kit.Log(ctx, s.deps.Log).WarnContext(ctx, "house: read after a change failed", "why", why(err))
		}
	}
	if st.own {
		// A change to the house is for the whole family, so a line in the
		// person's log carries no Thing: there is no rule that hides it.
		if id, ok := kit.Actor(ctx); ok {
			kit.Logs(ctx, kit.LogLine{PersonID: id, Kind: "changed", Title: st.title})
		}
	}
	return s.house(ctx)
}

// rereadEvery is the least time between two reads of the house that a scene
// or a vacuum forces, so a screen that runs them in a loop does not make the server
// read Home Assistant in a loop.
const rereadEvery = 5 * time.Second

// mayReread says a change may read the house again now, and notes that it did.
func (s *Service) mayReread() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.deps.Clock.Now()
	if !s.reread.IsZero() && now.Sub(s.reread) < rereadEvery {
		return false
	}
	s.reread = now
	return true
}

// sees refuses a thing in a part of the house the reader may not see as one
// that is not there.
func (s *Service) sees(ctx context.Context, d *device) error {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return err
	}
	if !sight.Can(true, partOf(d.Kind), thingAll) {
		return fmt.Errorf("house: %s: %w", d.Key, store.ErrNotFound)
	}
	return nil
}

// record says in Admin's Logs what was done and by whom (the person, or the
// wall: the context knows). It names things and never says where Home
// Assistant is. A failure to write the line does not undo the change.
func (s *Service) record(ctx context.Context, kind, title, detail string, refused error) {
	err := kit.Record(ctx, s.deps, kit.Entry{
		Module: ID, Kind: kind, Title: title, Detail: detail, Refused: refused != nil, Err: refused,
	})
	if err != nil {
		kit.Log(ctx, s.deps.Log).WarnContext(ctx, "house: could not record a change", "why", "log write failed")
	}
}

// refuse is the sentence for an error from Home Assistant, and a line in the
// log that says the change did not happen.
func (s *Service) refuse(ctx context.Context, st step, err error) error {
	refusal := s.refusal(ctx, err)
	if st.unmatched != "" && outside.StatusOf(err) == http.StatusBadRequest {
		refusal = kit.Refuse(st.unmatched)
	}
	var said home.Refused
	if !errors.As(refusal, &said) {
		// What went wrong is the platform's to log: its text names where
		// Home Assistant is, so the line here does not carry it.
		s.record(ctx, "change", st.title, "It failed.", errors.New("house: the change failed"))
		return refusal
	}
	s.record(ctx, "change", st.title, said.Msg, refusal)
	return refusal
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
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
