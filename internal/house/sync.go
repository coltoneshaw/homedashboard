package house

import (
	"context"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

const (
	// syncEvery is how often Home Assistant is read when nobody is looking;
	// syncWatchedEvery is how often while a House screen is open.
	syncEvery        = 5 * time.Minute
	syncWatchedEvery = time.Minute

	nameMax  = 80
	trackMax = 200

	// defaultLow and defaultHigh are the range the heating may be set to when
	// Home Assistant does not say (degrees Fahrenheit).
	defaultLow  = 50
	defaultHigh = 90
)

// signalKinds are the Home Assistant sensors the laundry room and the curb
// give: binary sensors a household makes with these names. The dryer may
// carry the minutes it has left in a minutes_left attribute.
var signalKinds = map[string]string{
	"binary_sensor.washer_waiting": kindWasher,
	"binary_sensor.dryer_running":  kindDryer,
	"binary_sensor.bins_out":       kindBins,
}

// pull is the Sync: it reads every Entity and the areas of the lights and
// speakers, and brings house_devices in step. A run that fails anywhere
// leaves what it had. A change made at the wall while the run was reading is
// not undone (putSynced).
func (s *Service) pull(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
	h, err := newHub(conn)
	if err != nil {
		return home.SyncReport{}, err
	}
	gen, err := changesSoFar(ctx, s.deps.DB)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("house: sync: %w", err)
	}
	states, skipped, err := h.states(ctx)
	if err != nil {
		return home.SyncReport{}, err
	}
	said, err := h.names(ctx)
	if err != nil {
		return home.SyncReport{}, err
	}
	now := s.deps.Clock.Now()
	found := devicesOf(states, said, now)
	// An empty answer from a house that had things is Home Assistant starting
	// up or its states unreadable, not a house with nothing in it: the last
	// copy stays, and the run says it failed.
	if len(found) == 0 {
		held, err := holdsDevices(ctx, s.deps.DB)
		if err != nil {
			return home.SyncReport{}, fmt.Errorf("house: sync: %w", err)
		}
		if held {
			return home.SyncReport{}, fmt.Errorf("house: home assistant sent no devices: %w", outside.ErrUnreachable)
		}
	}

	changed := 0
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if sample, err := holdsOnlySample(ctx, tx); err != nil {
			return err
		} else if sample {
			if err := deleteSample(ctx, tx); err != nil {
				return err
			}
			changed++
		}
		keys := make([]string, 0, len(found))
		for i := range found {
			keys = append(keys, found[i].Key)
			moved, err := putSynced(ctx, tx, &found[i], gen)
			if err != nil {
				return err
			}
			if moved {
				changed++
			}
		}
		gone, err := markGone(ctx, tx, keys, gen, now)
		if err != nil {
			return err
		}
		changed += gone
		keys, names := areasOf(said.rooms)
		areas, err := putAreas(ctx, tx, keys, names, now)
		if err != nil {
			return err
		}
		changed += areas
		return markSynced(ctx, tx, now)
	})
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("house: sync: %w", err)
	}
	cameras := map[string]bool{}
	for i := range found {
		cameras[found[i].Key] = found[i].Kind == kindCamera
	}
	s.forgetPictures(cameras)
	report := home.SyncReport{Fetched: len(states) + skipped, Changed: changed}
	if skipped > 0 {
		report.Summary = fmt.Sprintf("%d of %d things could not be read and were skipped.", skipped, report.Fetched)
	}
	return report, nil
}

// onlySample is the integration's answer to whether the module holds only
// what a seed wrote.
func (s *Service) onlySample(ctx context.Context) (bool, error) {
	return holdsOnlySample(ctx, s.deps.DB)
}

// devicesOf is the devices among Home Assistant's entities: the kinds the
// screens draw, each once. An Entity of any other kind, or one that has no
// number a screen needs, is left out.
func devicesOf(states []Entity, said names, at time.Time) []device {
	out := make([]device, 0, len(states))
	seen := map[string]bool{}
	for i := range states {
		d, ok := deviceOf(&states[i], said, at)
		if !ok || seen[d.Key] {
			continue
		}
		seen[d.Key] = true
		out = append(out, d)
	}
	return out
}

func deviceOf(e *Entity, said names, at time.Time) (device, bool) {
	domain, _, found := strings.Cut(e.ID, ".")
	name := plainText(e.Attrs.Name, nameMax)
	if !found || !textOK(e.ID) || len(e.ID) < 3 || len(e.ID) > 120 {
		return device{}, false
	}
	if name == "" {
		name = plainText(e.ID, nameMax)
	}
	d := device{Key: e.ID, Name: name, UpdatedAt: at}
	// A thing Home Assistant cannot reach is kept as unreachable, not as off
	// or unlocked: a light, speaker, door, the garage and the heating. The
	// vacuum says it in its own state.
	lost := e.State == "unavailable" || e.State == "unknown"
	if lost && domain != "vacuum" {
		u := stateUnreachable
		d.State = &u
	}
	switch domain {
	case "light":
		d.Kind, d.IsOn = kindLight, e.State == "on"
		d.RoomName, d.RoomKey = roomOf(said.areas[e.ID])
	case "scene":
		d.Kind, d.NeedsPin, d.State = kindScene, true, nil
	case "media_player":
		d.Kind, d.IsOn = kindSpeaker, e.State == "playing"
		d.RoomName, d.RoomKey = roomOf(said.areas[e.ID])
		volume := 0
		if e.Attrs.Volume != nil {
			volume = clamp(int(math.Round(*e.Attrs.Volume*100)), 0, 100)
		}
		d.Level = &volume
		d.Track, d.Artist = optional(e.Attrs.Title, trackMax), optional(e.Attrs.Artist, trackMax)
	case "camera":
		d.Kind, d.State = kindCamera, nil
	case "lock":
		d.Kind, d.IsOn, d.NeedsPin = kindLock, e.State == "locked", true
	case "cover":
		if e.Attrs.DeviceClass != "garage" {
			return device{}, false
		}
		d.Kind, d.IsOn, d.NeedsPin = kindGarage, e.State == "open" || e.State == "opening", true
	case "switch", "input_boolean":
		d.Kind, d.IsOn, d.NeedsPin = kindSwitch, e.State == "on", true
		d.RoomName, d.RoomKey = roomIfAny(said.areas[e.ID])
	case "sensor":
		return sensorOf(&d, e, sensorWhat, lost, said)
	case "binary_sensor":
		kind, ok := signalKinds[e.ID]
		if !ok {
			return sensorOf(&d, e, binaryWhat, lost, said)
		}
		d.Kind, d.IsOn, d.State = kind, e.State == "on", nil
		if kind == kindDryer && d.IsOn && e.Attrs.MinutesLeft != nil {
			left := clamp(int(math.Round(*e.Attrs.MinutesLeft)), 0, 1000)
			d.Level = &left
		}
	case "climate":
		if e.Attrs.Target == nil || e.Attrs.Current == nil {
			if !lost {
				return device{}, false
			}
			// Home Assistant drops the numbers of a thermostat it cannot
			// reach; it is kept with none.
			low, high := defaultLow, defaultHigh
			d.Kind, d.NeedsPin, d.Low, d.High = kindClimate, true, &low, &high
			break
		}
		target, inside := clamp(int(math.Round(*e.Attrs.Target)), 0, 100), clamp(int(math.Round(*e.Attrs.Current)), -50, 150)
		low, high := defaultLow, defaultHigh
		if e.Attrs.MinTemp != nil && e.Attrs.MaxTemp != nil {
			low, high = clamp(int(math.Round(*e.Attrs.MinTemp)), -50, 150), clamp(int(math.Round(*e.Attrs.MaxTemp)), -50, 150)
		}
		if low > high {
			low, high = defaultLow, defaultHigh
		}
		d.Kind, d.Level, d.Inside, d.NeedsPin, d.Low, d.High = kindClimate, &target, &inside, true, &low, &high
	case "vacuum":
		state := vacuumState(e.State)
		d.Kind, d.State, d.IsOn = kindVacuum, &state, state == "cleaning"
		d.Level = batteryOf(e, said.batteries[e.ID])
		d.CanCleanRooms = e.Attrs.Features&CleanAreaFeature != 0
	default:
		return device{}, false
	}
	return d, true
}

// sensorWhat is what a sensor measures, by Home Assistant's device_class.
// A sensor of any other class is left out.
var sensorWhat = map[string]string{
	"temperature":                      "temperature",
	"humidity":                         "humidity",
	"battery":                          "battery",
	"power":                            "power",
	"illuminance":                      "light_level",
	"aqi":                              "air",
	"carbon_dioxide":                   "air",
	"pm25":                             "air",
	"pm10":                             "air",
	"volatile_organic_compounds":       "air",
	"volatile_organic_compounds_parts": "air",
}

// binaryWhat is what a yes or no sensor says, by Home Assistant's
// device_class: open, moving, wet or smoke. Any other class is left out.
var binaryWhat = map[string]string{
	"door":        "door",
	"garage_door": "door",
	"window":      "window",
	"motion":      "motion",
	"occupancy":   "motion",
	"moisture":    "leak",
	"smoke":       "smoke",
}

// unitMax is the longest unit kept.
const unitMax = 16

// sensorOf fills a sensor from what Home Assistant says of it. A sensor of no
// class in whats is left out, and so is a reading that is not a number. One
// Home Assistant cannot reach is kept, unreachable, with no reading.
func sensorOf(d *device, e *Entity, whats map[string]string, lost bool, said names) (device, bool) {
	what, ok := whats[e.Attrs.DeviceClass]
	if !ok {
		return device{}, false
	}
	d.Kind, d.What = kindSensor, &what
	d.RoomName, d.RoomKey = roomIfAny(said.areas[e.ID])
	if lost {
		return *d, true
	}
	if isBinary(e.ID) {
		d.IsOn = e.State == "on"
		return *d, true
	}
	value, ok := readingOf(e.State)
	if !ok {
		return device{}, false
	}
	d.Reading, d.Unit = &value, optional(e.Attrs.Unit, unitMax)
	return *d, true
}

// readingOf is a sensor's state as a number with at most one decimal, as
// text. False when it is not a finite number of a sane size.
func readingOf(state string) (string, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(state), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || math.Abs(f) >= 1e9 {
		return "", false
	}
	f = math.Round(f*10) / 10
	if f == 0 {
		f = 0 // no "-0"
	}
	return strconv.FormatFloat(f, 'f', -1, 64), true
}

// isBinary says an entity is a yes or no sensor.
func isBinary(id string) bool { return strings.HasPrefix(id, "binary_sensor.") }

// roomIfAny is the room of an area, or none when Home Assistant has put the
// thing in no area: a switch or a sensor is not put in "Other".
func roomIfAny(area string) (name, key *string) {
	if plainText(area, nameMax) == "" {
		return nil, nil
	}
	return roomOf(area)
}

// CleanAreaFeature is the flag in a vacuum's supported_features that says it
// cleans areas: VacuumEntityFeature.CLEAN_AREA in Home Assistant's
// homeassistant/components/vacuum/const.py. Its service is vacuum.clean_area.
const CleanAreaFeature = 16384

// stateUnreachable is the state of a thing Home Assistant cannot reach.
const stateUnreachable = "unreachable"

// areasOf is the areas among what the template named, each with a name and
// an id fit to keep, in the order of their ids. Never nil, so an empty read
// hides every area rather than none.
func areasOf(rooms map[string]string) (keys, names []string) {
	keys, names = []string{}, []string{}
	for _, id := range slices.Sorted(maps.Keys(rooms)) {
		name := plainText(rooms[id], nameMax)
		if name == "" || id == "" || !textOK(id) || len(id) > 120 {
			continue
		}
		keys, names = append(keys, id), append(names, name)
	}
	return keys, names
}

// vacuumState is a vacuum's state in the module's words. Home Assistant's
// own states pass as they are; one it cannot reach is unreachable, and any
// other word is idle.
func vacuumState(said string) string {
	switch said {
	case "docked", "cleaning", "paused", "returning", "idle", "error":
		return said
	case "unavailable", "unknown", "":
		return "unreachable"
	}
	return "idle"
}

// batteryOf is a vacuum's battery: its battery_level attribute when it has
// one, as older vacuums do, else what its device's battery sensor says. Nil
// when neither is a number.
func batteryOf(e *Entity, sensor string) *int {
	level := e.Attrs.Battery
	if level == nil {
		f, err := strconv.ParseFloat(strings.TrimSpace(sensor), 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return nil
		}
		level = &f
	}
	n := clamp(int(math.Round(*level)), 0, 100)
	return &n
}

// roomOf is a room's name and its address from an area's name; a light in no
// area is in "Other".
func roomOf(area string) (name, key *string) {
	n := plainText(area, nameMax)
	if n == "" {
		n = otherRoom
	}
	k := roomKey(n)
	if k == "" {
		n, k = otherRoom, otherRoomKey
	}
	return &n, &k
}

// roomKey is a room's address: its name in lower case, words joined by
// hyphens. "" when the name has no letter or digit.
func roomKey(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		} else {
			dash = true
		}
	}
	return b.String()
}

// plainText is a name or title as one line a person reads: control and
// format characters (newline, tab, bidi overrides, zero width) and NUL are
// dropped, then it is clipped and trimmed.
func plainText(s string, limit int) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "")
	}
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(outside.Clip(s, limit))
}

// textOK is whether an id may be kept: valid UTF-8 with no control character.
func textOK(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsFunc(s, unicode.IsControl)
}

// optional is a cleaned text, nil when nothing is left.
func optional(s string, limit int) *string {
	if t := plainText(s, limit); t != "" {
		return &t
	}
	return nil
}

func clamp(n, low, high int) int { return min(max(n, low), high) }
