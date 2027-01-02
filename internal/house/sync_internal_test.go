package house

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestWhatHomeAssistantSaysIsCleanedAndKept(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	named := func(id, state, name string) Entity {
		e := Entity{ID: id, State: state}
		e.Attrs.Name = name
		return e
	}
	garage := named("cover.garage_door", "opening", "Garage")
	garage.Attrs.DeviceClass = "garage"
	blind := named("cover.blind", "open", "Blind")
	blind.Attrs.DeviceClass = "blind"
	heat := 70.0
	noInside := named("climate.upstairs", "heat", "Upstairs")
	noInside.Attrs.Target = &heat
	inside, cool, warm, wild, wildLow := 68.0, 7.0, 35.0, 9999.0, -9999.0
	ranged := func(id string, low, high *float64) Entity {
		e := named(id, "heat", "Heat")
		e.Attrs.Target, e.Attrs.Current = &heat, &inside
		e.Attrs.MinTemp, e.Attrs.MaxTemp = low, high
		return e
	}
	rangeIs := func(low, high int) func(device) bool {
		return func(d device) bool { return *d.Low == low && *d.High == high }
	}

	for _, tc := range []struct {
		name     string
		in       Entity
		areas    map[string]string
		wantName string
		want     bool
		check    func(device) bool
	}{
		{"a control character is dropped", named("light.a", "on", "Kit\tchen\nlamp"), nil, "Kitchenlamp", true, nil},
		{"a bidi override is dropped", named("light.b", "on", "Lamp\u202e"), nil, "Lamp", true, nil},
		{"a NUL is dropped", named("light.c", "on", "Lam\x00p"), nil, "Lamp", true, nil},
		{"a long name is clipped", named("light.d", "on", strings.Repeat("x", 300)), nil, strings.Repeat("x", nameMax), true, nil},
		{"no name falls back to the id", named("light.e", "on", ""), nil, "light.e", true, nil},
		{"a name of control characters falls back to the id", named("light.f", "on", "\n\t"), nil, "light.f", true, nil},
		{
			"an area is the room", named("light.g", "on", "Lamp"),
			map[string]string{"light.g": "Boys' room"},
			"Lamp", true,
			func(d device) bool { return *d.RoomName == "Boys' room" && *d.RoomKey == "boys-room" },
		},
		{
			"no area is Other", named("light.h", "off", "Lamp"), nil, "Lamp", true,
			func(d device) bool { return *d.RoomName == "Other" && *d.RoomKey == "other" },
		},
		{
			"an area with no letter is Other", named("light.i", "off", "Lamp"),
			map[string]string{"light.i": "!!!"},
			"Lamp", true,
			func(d device) bool { return *d.RoomName == "Other" && *d.RoomKey == "other" },
		},
		{"an unavailable light is off", named("light.j", "unavailable", "Lamp"), nil, "Lamp", true, func(d device) bool { return !d.IsOn }},
		{"a garage cover that is opening is open", garage, nil, "Garage", true, func(d device) bool { return d.IsOn && d.NeedsPin }},
		{"a cover that is not a garage is left out", blind, nil, "", false, nil},
		{"a climate without its numbers is left out", noInside, nil, "", false, nil},
		{"a range of its own is kept", ranged("climate.a", &cool, &warm), nil, "Heat", true, rangeIs(7, 35)},
		{"no range is the default", ranged("climate.b", nil, nil), nil, "Heat", true, rangeIs(50, 90)},
		{"only a minimum is the default", ranged("climate.c", &cool, nil), nil, "Heat", true, rangeIs(50, 90)},
		{"only a maximum is the default", ranged("climate.d", nil, &warm), nil, "Heat", true, rangeIs(50, 90)},
		{"a range that runs backwards is the default", ranged("climate.e", &warm, &cool), nil, "Heat", true, rangeIs(50, 90)},
		{"a wild range is held to the schema's", ranged("climate.f", &wildLow, &wild), nil, "Heat", true, rangeIs(-50, 150)},
		{"a sensor nobody named is left out", named("binary_sensor.motion", "on", "Motion"), nil, "", false, nil},
		{"another kind is left out", named("sensor.power", "12", "Power"), nil, "", false, nil},
		{"an id with a control character is left out", named("light.k\n", "on", "Lamp"), nil, "", false, nil},
		{"an id with no domain is left out", named("lamp", "on", "Lamp"), nil, "", false, nil},
		{"a scene asks for the PIN", named("scene.s", "unknown", "Movie"), nil, "Movie", true, func(d device) bool { return d.NeedsPin }},
		{"a light does not", named("light.l", "on", "Lamp"), nil, "Lamp", true, func(d device) bool { return !d.NeedsPin }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := devicesOf([]Entity{tc.in}, names{areas: tc.areas}, at)
			if (len(got) == 1) != tc.want {
				t.Fatalf("kept %d devices", len(got))
			}
			if !tc.want {
				return
			}
			if got[0].Name != tc.wantName {
				t.Errorf("named %q, want %q", got[0].Name, tc.wantName)
			}
			if tc.check != nil && !tc.check(got[0]) {
				t.Errorf("device %+v", got[0])
			}
		})
	}
	t.Run("one entity twice is one device", func(t *testing.T) {
		t.Parallel()
		e := named("light.m", "on", "Lamp")
		if got := devicesOf([]Entity{e, e}, names{}, at); len(got) != 1 {
			t.Errorf("%d devices", len(got))
		}
	})
}

func TestAVacuumIsItsStateAndBattery(t *testing.T) {
	t.Parallel()
	at := time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)
	level := func(f float64) *float64 { return &f }
	for _, tc := range []struct {
		name      string
		state     string
		attr      *float64
		sensor    string
		wantState string
		wantLevel int // -1 is none
	}{
		{"docked with its battery as an attribute", "docked", level(64), "", "docked", 64},
		{"cleaning with its battery on a sensor", "cleaning", nil, "87", "cleaning", 87},
		{"the attribute wins over the sensor", "paused", level(50), "90", "paused", 50},
		{"a sensor with a fraction is rounded", "returning", nil, "41.6", "returning", 42},
		{"a battery over 100 is held to 100", "idle", level(130), "", "idle", 100},
		{"an unavailable sensor is no battery", "error", nil, "unavailable", "error", -1},
		{"no battery at all is none", "docked", nil, "", "docked", -1},
		{"an unavailable vacuum is unreachable", "unavailable", nil, "", "unreachable", -1},
		{"an unknown vacuum is unreachable", "unknown", nil, "", "unreachable", -1},
		{"another word is idle", "mopping", nil, "", "idle", -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			e := Entity{ID: "vacuum.robot_vacuum", State: tc.state}
			e.Attrs.Name, e.Attrs.Battery = "Robot vacuum", tc.attr
			said := names{batteries: map[string]string{}}
			if tc.sensor != "" {
				said.batteries[e.ID] = tc.sensor
			}
			got := devicesOf([]Entity{e}, said, at)
			if len(got) != 1 {
				t.Fatalf("kept %d devices", len(got))
			}
			d := got[0]
			if d.Kind != kindVacuum || d.State == nil || *d.State != tc.wantState || d.IsOn != (tc.wantState == "cleaning") || d.NeedsPin {
				t.Errorf("device %+v", d)
			}
			switch {
			case tc.wantLevel < 0 && d.Level != nil:
				t.Errorf("battery %d, want none", *d.Level)
			case tc.wantLevel >= 0 && (d.Level == nil || *d.Level != tc.wantLevel):
				t.Errorf("battery %v, want %d", d.Level, tc.wantLevel)
			}
		})
	}
}

func TestARoomsAddress(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"Kitchen":      "kitchen",
		"Living room":  "living-room",
		"Boys' room":   "boys-room",
		"  Main  Bed ": "main-bed",
		"2nd floor":    "2nd-floor",
		"Café":         "caf",
		"!!!":          "",
		"":             "",
	} {
		if got := roomKey(in); got != want {
			t.Errorf("roomKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEachEntityIsReadOnItsOwn(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		raw     string
		skipped bool
		check   func(Entity) bool
	}{
		{
			"a plain one", `{"entity_id":"light.a","state":"on","attributes":{"friendly_name":"Kitchen"}}`, false,
			func(e Entity) bool { return e.Attrs.Name == "Kitchen" },
		},
		{"no attributes", `{"entity_id":"light.a","state":"on"}`, false, nil},
		{
			"a number in words is read", `{"entity_id":"climate.a","state":"heat","attributes":{"temperature":" 70.5 "}}`, false,
			func(e Entity) bool { return e.Attrs.Target != nil && *e.Attrs.Target == 70.5 },
		},
		{
			"a null number is none", `{"entity_id":"vacuum.a","state":"docked","attributes":{"battery_level":null}}`, false,
			func(e Entity) bool { return e.Attrs.Battery == nil },
		},
		{
			"a word where a number goes is left out", `{"entity_id":"media_player.a","state":"on","attributes":{"volume_level":"loud"}}`, false,
			func(e Entity) bool { return e.Attrs.Volume == nil },
		},
		{
			"a number where a word goes is left out", `{"entity_id":"light.a","state":"on","attributes":{"friendly_name":5,"device_class":true}}`, false,
			func(e Entity) bool { return e.Attrs.Name == "" && e.Attrs.DeviceClass == "" },
		},
		{
			"features in words are none", `{"entity_id":"vacuum.a","state":"docked","attributes":{"supported_features":"all"}}`, false,
			func(e Entity) bool { return e.Attrs.Features == 0 },
		},
		{
			"features with a fraction are none", `{"entity_id":"vacuum.a","state":"docked","attributes":{"supported_features":1.5}}`, false,
			func(e Entity) bool { return e.Attrs.Features == 0 },
		},
		{
			"features are read", `{"entity_id":"vacuum.a","state":"docked","attributes":{"supported_features":16384}}`, false,
			func(e Entity) bool { return e.Attrs.Features == CleanAreaFeature },
		},
		{"an id that is a number", `{"entity_id":3,"state":"on"}`, true, nil},
		{"no id", `{"state":"on"}`, true, nil},
		{"a state that is an object", `{"entity_id":"light.a","state":{}}`, true, nil},
		{"attributes that are a list", `{"entity_id":"light.a","state":"on","attributes":[1]}`, true, nil},
		{"not an object", `[]`, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, skipped := readStates([]json.RawMessage{json.RawMessage(tc.raw)})
			if (skipped == 1) != tc.skipped || len(got)+skipped != 1 {
				t.Fatalf("skipped %d, read %d", skipped, len(got))
			}
			if tc.check != nil && !tc.check(got[0]) {
				t.Errorf("read as %+v", got[0])
			}
		})
	}
}

func TestWhatHomeAssistantCannotReachIsUnreachable(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		id, state, class string
		want             string
	}{
		{"light.a", "unavailable", "", stateUnreachable},
		{"light.a", "unknown", "", stateUnreachable},
		{"light.a", "off", "", ""},
		{"media_player.a", "unavailable", "", stateUnreachable},
		{"lock.a", "unknown", "", stateUnreachable},
		{"cover.a", "unavailable", "garage", stateUnreachable},
		{"climate.a", "unavailable", "", stateUnreachable},
		{"scene.a", "unknown", "", ""},
		{"camera.a", "unavailable", "", ""},
		{"vacuum.a", "unavailable", "", stateUnreachable},
	} {
		t.Run(tc.id+" "+tc.state, func(t *testing.T) {
			t.Parallel()
			e := Entity{ID: tc.id, State: tc.state}
			e.Attrs.DeviceClass = tc.class
			d, ok := deviceOf(&e, names{}, at)
			if !ok {
				t.Fatal("left out")
			}
			if got := deref(d.State); got != tc.want {
				t.Errorf("state %q, want %q", got, tc.want)
			}
			if d.IsOn {
				t.Error("an unreachable thing is on")
			}
		})
	}
}
