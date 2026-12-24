package house

import (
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
			got := devicesOf([]Entity{tc.in}, tc.areas, at)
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
		if got := devicesOf([]Entity{e, e}, nil, at); len(got) != 1 {
			t.Errorf("%d devices", len(got))
		}
	})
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
