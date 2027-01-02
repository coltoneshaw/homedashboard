package house

import (
	"maps"
	"slices"
	"time"
)

// sampleHouse is the one house the seed and the stand-in Home Assistant
// share, so a seeded wall and a synced one show the same rooms, and the first
// real sync finds the same entities it replaces. The rooms and lights are a
// family's usual ones; nothing in it is a real address.
type sampleThing struct {
	id, name, area string
	// on is on, locked, open or playing.
	on bool
}

var sampleLights = []sampleThing{
	{"light.kitchen_ceiling", "Ceiling", "Kitchen", true},
	{"light.kitchen_island", "Island", "Kitchen", true},
	{"light.kitchen_counter", "Counter", "Kitchen", false},
	{"light.living_ceiling", "Ceiling", "Living room", false},
	{"light.living_lamp", "Lamp", "Living room", true},
	{"light.living_tree", "Christmas tree", "Living room", true},
	{"light.dining_table", "Over the table", "Dining room", false},
	{"light.hall_ceiling", "Ceiling", "Hall", true},
	{"light.hall_stairs", "Stairs", "Hall", false},
	{"light.boys_ceiling", "Ceiling", "Boys' room", false},
	{"light.boys_night", "Night light", "Boys' room", false},
	{"light.playroom_ceiling", "Ceiling", "Playroom", true},
	{"light.playroom_lamp", "Lamp", "Playroom", true},
	{"light.main_ceiling", "Ceiling", "Main bedroom", false},
	{"light.main_lamps", "Bedside lamps", "Main bedroom", false},
	{"light.porch", "Porch light", "", false},
}

var sampleScenes = []sampleThing{
	{id: "scene.movie_night", name: "Movie night"},
	{id: "scene.bedtime", name: "Bedtime"},
	{id: "scene.good_morning", name: "Good morning"},
	{id: "scene.everything_off", name: "Everything off"},
}

// sampleScenesAsking are the seeded scenes that ask for a parent's PIN: the
// one that locks up. The others only set lights and sound, so a seeded house
// is usable by a kid. A scene Home Assistant adds asks until a parent clears it.
var sampleScenesAsking = []string{"scene.bedtime"}

var sampleSwitches = []sampleThing{
	{"switch.kitchen_coffee", "Coffee maker", "Kitchen", false},
	{"input_boolean.living_heater", "Space heater", "Living room", false},
}

// sampleSwitchesAsking are the seeded switches that ask for a parent's PIN:
// the heater. A switch Home Assistant adds asks until a parent clears it.
var sampleSwitchesAsking = []string{"input_boolean.living_heater"}

// sampleSensor is a sensor of the sample house: a reading with its unit, or
// a yes or no sensor with no unit.
type sampleSensor struct {
	id, name, area, class, state, unit string
}

var sampleSensors = []sampleSensor{
	{"sensor.kitchen_temperature", "Kitchen temperature", "Kitchen", "temperature", "68.4", "°F"},
	{"sensor.living_humidity", "Living room humidity", "Living room", "humidity", "41", "%"},
	{"binary_sensor.hall_front_door", "Front door", "Hall", "door", "off", ""},
	{"binary_sensor.hall_motion", "Hall motion", "Hall", "motion", "on", ""},
	{"binary_sensor.kitchen_leak", "Under the sink", "Kitchen", "moisture", "off", ""},
}

type sampleSpeaker struct {
	sampleThing
	track, artist string
	volume        float64
}

var sampleSpeakers = []sampleSpeaker{
	{sampleThing{"media_player.kitchen", "Kitchen speaker", "Kitchen", true}, "Jingle Bell Rock", "Bobby Helms", 0.4},
	{sampleThing{"media_player.living_room", "Living room speaker", "Living room", false}, "Linus and Lucy", "Vince Guaraldi Trio", 0.3},
	{sampleThing{"media_player.boys_room", "Boys' room speaker", "Boys' room", false}, "Sleepy time stories", "Bedtime playlist", 0.2},
}

var sampleCameras = []sampleThing{
	{id: "camera.front_door", name: "Front door"},
	{id: "camera.driveway", name: "Driveway"},
	{id: "camera.back_yard", name: "Back yard"},
	{id: "camera.playroom", name: "Playroom"},
	{id: SampleMapCamera, name: "Vacuum map"},
}

var sampleLocks = []sampleThing{
	{"lock.front_door", "Front door", "", true},
	{"lock.back_door", "Back door", "", false},
}

// SampleStates is the house as Home Assistant's /api/states says it. The seed
// writes the same entities as rows and the stand-in serves them.
func SampleStates() []Entity {
	out := make([]Entity, 0, len(sampleLights)+len(sampleScenes)+len(sampleSpeakers)+len(sampleCameras)+len(sampleLocks)+len(sampleSwitches)+len(sampleSensors)+6)
	named := func(id, state, name string) Entity {
		e := Entity{ID: id, State: state}
		e.Attrs.Name = name
		return e
	}
	onOff := func(on bool) string {
		if on {
			return "on"
		}
		return "off"
	}
	for _, l := range sampleLights {
		out = append(out, named(l.id, onOff(l.on), l.name))
	}
	for _, sw := range sampleSwitches {
		out = append(out, named(sw.id, onOff(sw.on), sw.name))
	}
	for _, se := range sampleSensors {
		e := named(se.id, se.state, se.name)
		e.Attrs.DeviceClass, e.Attrs.Unit = se.class, se.unit
		out = append(out, e)
	}
	for _, sc := range sampleScenes {
		out = append(out, named(sc.id, "2026-12-20T09:00:00+00:00", sc.name))
	}
	for _, sp := range sampleSpeakers {
		state := "paused"
		if sp.on {
			state = "playing"
		}
		e := named(sp.id, state, sp.name)
		e.Attrs.Volume = &sp.volume
		e.Attrs.Title, e.Attrs.Artist = sp.track, sp.artist
		out = append(out, e)
	}
	for _, c := range sampleCameras {
		out = append(out, named(c.id, "idle", c.name))
	}
	for _, lk := range sampleLocks {
		state := "unlocked"
		if lk.on {
			state = "locked"
		}
		out = append(out, named(lk.id, state, lk.name))
	}
	vacuum := named(sampleVacuum, "docked", "Robot vacuum")
	vacuum.Attrs.Features = sampleVacuumFeatures
	garage := named("cover.garage_door", "open", "Garage door")
	garage.Attrs.DeviceClass = "garage"
	heat, inside, low, high := 70.0, 68.0, 50.0, 90.0
	climate := named("climate.house", "heat", "Heating")
	climate.Attrs.Target, climate.Attrs.Current = &heat, &inside
	climate.Attrs.MinTemp, climate.Attrs.MaxTemp = &low, &high
	out = append(out, garage, climate,
		named("binary_sensor.washer_waiting", "on", "Washer waiting"),
		named("binary_sensor.dryer_running", "off", "Dryer running"),
		named("binary_sensor.bins_out", "off", "Bins out"),
		vacuum)
	return out
}

// SampleAreas is the area of each sample light, speaker, switch and sensor, as Home
// Assistant's template says it. A light in no area is left out.
func SampleAreas() map[string]string {
	areas := map[string]string{}
	for _, l := range sampleLights {
		if l.area != "" {
			areas[l.id] = l.area
		}
	}
	for _, sp := range sampleSpeakers {
		areas[sp.id] = sp.area
	}
	for _, sw := range sampleSwitches {
		areas[sw.id] = sw.area
	}
	for _, se := range sampleSensors {
		areas[se.id] = se.area
	}
	return areas
}

// sampleVacuum is the sample vacuum that cleans rooms. Like a newer vacuum
// it has no battery_level attribute: its battery is a sensor of its device.
const (
	sampleVacuum = "vacuum.robot_vacuum"
	// SampleMapCamera is the camera the seed picks as the sample vacuum's
	// map; the stand-in draws it as a plain gray square.
	SampleMapCamera = "camera.vacuum_map"
	// sampleVacuumFeatures is what it says it does: start, pause, stop,
	// return home, state and clean area.
	sampleVacuumFeatures = WholeCleanFeatures + CleanAreaFeature
)

// WholeCleanFeatures is the supported_features of a vacuum that cleans only
// the whole house: start, pause, stop, return home and state, from
// VacuumEntityFeature in Home Assistant's const.py.
const WholeCleanFeatures = 8192 + 4 + 8 + 16 + 4096

// sampleRooms is every area of the sample house by Home Assistant's id for
// it: the rooms of the lights and speakers, and a laundry room with neither.
var sampleRooms = map[string]string{
	"kitchen": "Kitchen", "living_room": "Living room", "dining_room": "Dining room", "hall": "Hall",
	"boys_room": "Boys' room", "playroom": "Playroom", "main_bedroom": "Main bedroom", "laundry_room": "Laundry room",
}

// SampleRooms is every area of the sample house by its id, as Home
// Assistant's template says it.
func SampleRooms() map[string]string { return maps.Clone(sampleRooms) }

// SampleMatchedRooms is the areas the sample vacuum has matched to its own
// map: the stand-in refuses to clean any other, as Home Assistant does.
func SampleMatchedRooms() []string {
	return []string{"kitchen", "living_room", "dining_room", "hall", "playroom", "laundry_room"}
}

// sampleTicks is the rooms the seed ticks for the sample vacuum.
var sampleTicks = []string{"kitchen", "hall", "living_room"}

// SampleBatteries is the battery sensor's state of each sample vacuum, as
// Home Assistant's template says it.
func SampleBatteries() map[string]string {
	return map[string]string{sampleVacuum: "87"}
}

// sampleDevices is the sample house as the rows a sync would write.
func sampleDevices(at time.Time) []device {
	out := devicesOf(SampleStates(), names{areas: SampleAreas(), batteries: SampleBatteries(), rooms: SampleRooms()}, at)
	for i := range out {
		out[i].IsSample = true
		if out[i].Kind == kindScene {
			out[i].NeedsPin = slices.Contains(sampleScenesAsking, out[i].Key)
		}
		if out[i].Kind == kindSwitch {
			out[i].NeedsPin = slices.Contains(sampleSwitchesAsking, out[i].Key)
		}
	}
	return out
}

// sampleAreas is the sample house's areas as the rows a sync would write.
func sampleAreas(at time.Time) []area {
	keys, names := areasOf(sampleRooms)
	out := make([]area, len(keys))
	for i := range keys {
		out[i] = area{Key: keys[i], Name: names[i], IsSample: true, UpdatedAt: at}
	}
	return out
}
