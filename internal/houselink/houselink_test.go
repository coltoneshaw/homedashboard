package houselink_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/houselink"
)

// recorded is docs/house-link/v1.json.
type recorded struct {
	Protocol int `json:"protocol"`
	Messages map[string]struct {
		Direction houselink.Direction `json:"direction"`
		Message   json.RawMessage     `json:"message"`
		Refused   string              `json:"refused"`
	} `json:"messages"`
}

func readRecorded(t *testing.T) recorded {
	t.Helper()
	b, err := os.ReadFile("../../docs/house-link/v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var r recorded
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// same says two JSON documents hold the same values.
func same(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatal(err)
	}
	return reflect.DeepEqual(x, y)
}

var closeIn = regexp.MustCompile(`\b(4\d{3})\b`)

func TestEveryRecordedMessageDecodesAndEncodesTheSame(t *testing.T) {
	t.Parallel()
	r := readRecorded(t)
	if r.Protocol != houselink.Protocol {
		t.Fatalf("v1.json is protocol %d, the package speaks %d", r.Protocol, houselink.Protocol)
	}
	if len(r.Messages) < 40 {
		t.Fatalf("only %d recorded messages", len(r.Messages))
	}
	for name, rec := range r.Messages {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var frame bytes.Buffer
			if err := json.Compact(&frame, rec.Message); err != nil {
				t.Fatal(err)
			}
			m, err := houselink.Decode(frame.Bytes(), rec.Direction)
			if rec.Refused != "" {
				found := closeIn.FindStringSubmatch(rec.Refused)
				if found == nil {
					t.Fatalf("refused names no close code: %q", rec.Refused)
				}
				want, _ := strconv.Atoi(found[1])
				var refusal *houselink.RefusalError
				if !errors.As(err, &refusal) || int(refusal.Close) != want {
					t.Fatalf("got %v, want a refusal with %d", err, want)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if m.Direction() != rec.Direction {
				t.Fatalf("direction %s, recorded %s", m.Direction(), rec.Direction)
			}
			out, err := houselink.Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			if !same(t, out, frame.Bytes()) {
				t.Fatalf("encoded\n%s\nrecorded\n%s", out, frame.Bytes())
			}
		})
	}
}

func TestWelcomeSendsTheLimits(t *testing.T) {
	t.Parallel()
	r := readRecorded(t)
	m, err := houselink.Decode(r.Messages["welcome"].Message, houselink.Down)
	if err != nil {
		t.Fatal(err)
	}
	w, ok := m.(*houselink.Welcome)
	if !ok {
		t.Fatalf("welcome decoded as %T", m)
	}
	if w.Limits != houselink.CurrentLimits() {
		t.Fatalf("v1.json's limits %+v, the package's %+v", w.Limits, houselink.CurrentLimits())
	}
	if w.Protocol != houselink.Protocol || w.DeadlineSeconds != houselink.DeadlineSeconds || w.HeartbeatSeconds != houselink.HeartbeatSeconds {
		t.Fatalf("welcome %+v", w)
	}
}

func TestTheReadLimits(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		got, want int
	}{
		{"one frame", houselink.FrameBytes, 65536},
		{"the snapshot", houselink.SnapshotBytes, 1048576},
		{"a picture", houselink.PictureBytes, 2097152},
		{"a picture's frame", houselink.PictureFrameBytes, 2800300},
		{"a whole picture as base64 fits the frame with room", houselink.PictureFrameBytes - base64.StdEncoding.EncodedLen(houselink.PictureBytes), 4096},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if c.got != c.want {
				t.Fatalf("got %d, want %d", c.got, c.want)
			}
		})
	}
}

func TestEachCloseCodeHasAnErrorCode(t *testing.T) {
	t.Parallel()
	cases := []struct {
		close houselink.CloseCode
		word  string
	}{
		{houselink.CloseNormal, ""},
		{houselink.CloseRevoked, "revoked"},
		{houselink.CloseVersion, "version"},
		{houselink.CloseAlreadyLinked, "already_linked"},
		{houselink.CloseTooBig, "too_big"},
		{houselink.CloseTooFast, "too_fast"},
		{houselink.CloseNotProtocol, "not_protocol"},
	}
	for _, c := range cases {
		t.Run(strconv.Itoa(int(c.close)), func(t *testing.T) {
			t.Parallel()
			word, ok := houselink.ErrorCodeFor(c.close)
			if word != c.word || ok != (c.word != "") {
				t.Fatalf("got %q %v, want %q", word, ok, c.word)
			}
		})
	}
}

// thing is a state frame around one thing's JSON.
func thing(fields string) string { return `{"type":"state","thing":{` + fields + `}}` }

func TestDecodeTakes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		from  houselink.Direction
		frame string
	}{
		{"a switch from an input boolean", houselink.Up, thing(`"id":"input_boolean.guest","kind":"switch","name":"Guest","reachable":true,"on":true`)},
		{"a sensor reading motion", houselink.Up, thing(`"id":"binary_sensor.hall_motion","kind":"sensor","name":"Hall","reachable":true,"reads":"motion","on":false`)},
		{"a number sensor with no unit", houselink.Up, thing(`"id":"sensor.count","kind":"sensor","name":"Count","reachable":true,"reads":"number","value":-12.125`)},
		{"a speaker with no track", houselink.Up, thing(`"id":"media_player.den","kind":"speaker","name":"Den","reachable":true,"playing":false,"volume":0`)},
		{"a vacuum with no battery", houselink.Up, thing(`"id":"vacuum.v","kind":"vacuum","name":"V","reachable":true,"state":"error","canCleanRooms":false`)},
		{"a dryer with no minutes", houselink.Up, thing(`"id":"binary_sensor.dryer","kind":"dryer","name":"Dryer","reachable":true,"on":false`)},
		{"an unreachable climate with one null", houselink.Up, thing(`"id":"climate.den","kind":"climate","name":"Den","reachable":false,"target":70,"inside":null,"low":50,"high":90`)},
		{"an empty snapshot", houselink.Up, `{"type":"snapshot","areas":[],"things":[]}`},
		{"a name kept to 200 characters", houselink.Up, thing(`"id":"light.l","kind":"light","name":"` + strings.Repeat("é", 200) + `","reachable":true,"on":true`)},
		{"a notice with no expiry", houselink.Up, `{"type":"notice","id":"h-1","notice":{"type":"house.leak","kind":"standing","level":"urgent","title":"Water under the sink"}}`},
		{"vacuum start", houselink.Down, `{"type":"command","id":"c-1","do":"start","things":["vacuum.v"]}`},
		{"vacuum pause", houselink.Down, `{"type":"command","id":"c-1","do":"pause","things":["vacuum.v"]}`},
		{"garage open", houselink.Down, `{"type":"command","id":"c-1","do":"open","things":["cover.g"]}`},
		{"an input boolean on", houselink.Down, `{"type":"command","id":"c-1","do":"on","things":["input_boolean.guest"]}`},
		{"volume 0", houselink.Down, `{"type":"command","id":"c-1","do":"volume","things":["media_player.den"],"volume":0}`},
		{"an answer too late", houselink.Up, `{"type":"answer","id":"c-1","ok":false,"error":"late"}`},
		{"a reply too many", houselink.Down, `{"type":"reply","id":"h-1","ok":false,"error":"too_many","message":"Too many notices. Try again in a minute."}`},
		{"six levels", houselink.Down, `{"type":"facts","facts":{"away":{"on":true}}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if _, err := houselink.Decode([]byte(c.frame), c.from); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDecodeRefuses(t *testing.T) {
	t.Parallel()
	light := `"id":"light.kitchen","kind":"light","name":"Kitchen","reachable":true`
	tooManyThings := `{"type":"snapshot","areas":[],"things":[` +
		strings.TrimSuffix(strings.Repeat(`{`+light+`,"on":true},`, houselink.MaxThings+1), ",") + `]}`
	tooManyAreas := `{"type":"areas","areas":[` +
		strings.TrimSuffix(strings.Repeat(`{"id":"a","name":"A"},`, houselink.MaxAreas+1), ",") + `]}`
	bigPicture := `{"type":"answer","id":"c-1","ok":true,"picture":"` +
		base64.StdEncoding.EncodeToString(make([]byte, houselink.PictureBytes+1)) + `"}`
	const (
		no  = houselink.CloseNotProtocol
		big = houselink.CloseTooBig
	)
	cases := []struct {
		name  string
		from  houselink.Direction
		frame string
		close houselink.CloseCode
	}{
		// The frame itself.
		{"not JSON", houselink.Up, `{"type":`, no},
		{"an array", houselink.Up, `[{"type":"gone","id":"light.a"}]`, no},
		{"two messages in a frame", houselink.Up, `{"type":"gone","id":"light.a"}{"type":"gone","id":"light.b"}`, no},
		{"a key twice", houselink.Up, `{"type":"gone","id":"light.a","id":"lock.front_door"}`, no},
		{"a key twice inside a thing", houselink.Up, thing(light + `,"on":true,"on":false`), no},
		{"seven levels", houselink.Down, `{"type":"facts","facts":{"away":{"on":[[[[true]]]]}}}`, no},
		{"no type", houselink.Up, `{"id":"light.a"}`, no},
		{"an unknown type", houselink.Up, `{"type":"ping"}`, no},
		{"a down message coming up", houselink.Up, `{"type":"command","id":"c-1","do":"on","things":["light.a"]}`, no},
		{"an up message going down", houselink.Down, `{"type":"gone","id":"light.a"}`, no},
		{"an unknown field", houselink.Up, `{"type":"gone","id":"light.a","why":"x"}`, no},
		{"a field of the wrong type", houselink.Up, `{"type":"gone","id":5}`, no},

		// hello and error.
		{"hello with no versions", houselink.Up, `{"type":"hello","protocols":[],"integration":"1","homeAssistant":"1"}`, no},
		{"hello with nine versions", houselink.Up, `{"type":"hello","protocols":[1,2,3,4,5,6,7,8,9],"integration":"1","homeAssistant":"1"}`, no},
		{"hello with version 0", houselink.Up, `{"type":"hello","protocols":[0],"integration":"1","homeAssistant":"1"}`, no},
		{"hello with a long version string", houselink.Up, `{"type":"hello","protocols":[1],"integration":"` + strings.Repeat("1", 33) + `","homeAssistant":"1"}`, no},
		{"hello with a newline", houselink.Up, `{"type":"hello","protocols":[1],"integration":"1\n2","homeAssistant":"1"}`, no},
		{"an unknown error code", houselink.Down, `{"type":"error","code":"nope","message":"No."}`, no},
		{"an error with a long message", houselink.Down, `{"type":"error","code":"too_big","message":"` + strings.Repeat("a", 201) + `"}`, no},

		// The snapshot and areas.
		{"a snapshot with no things", houselink.Up, `{"type":"snapshot","areas":[]}`, no},
		{"a snapshot with no areas", houselink.Up, `{"type":"snapshot","things":[]}`, no},
		{"501 things", houselink.Up, tooManyThings, big},
		{"201 areas", houselink.Up, tooManyAreas, big},
		{"a thing twice", houselink.Up, `{"type":"snapshot","areas":[],"things":[{` + light + `,"on":true},{` + light + `,"on":false}]}`, no},
		{"two washers", houselink.Up, `{"type":"snapshot","areas":[],"things":[` +
			`{"id":"binary_sensor.a","kind":"washer","name":"A","reachable":true,"on":true},` +
			`{"id":"binary_sensor.b","kind":"washer","name":"B","reachable":true,"on":true}]}`, no},
		{"an area twice", houselink.Up, `{"type":"areas","areas":[{"id":"a","name":"A"},{"id":"a","name":"B"}]}`, no},
		{"an area with a blank name", houselink.Up, `{"type":"areas","areas":[{"id":"a","name":" \u200b "}]}`, no},
		{"an area with a long name", houselink.Up, `{"type":"areas","areas":[{"id":"a","name":"` + strings.Repeat("a", 81) + `"}]}`, no},
		{"an area with a long id", houselink.Up, `{"type":"areas","areas":[{"id":"` + strings.Repeat("a", 121) + `","name":"A"}]}`, no},

		// The id and the kind.
		{"an id with capitals", houselink.Up, thing(`"id":"light.Kitchen","kind":"light","name":"K","reachable":true,"on":true`), no},
		{"an id with no dot", houselink.Up, thing(`"id":"light","kind":"light","name":"K","reachable":true,"on":true`), no},
		{"an id too long", houselink.Up, thing(`"id":"light.` + strings.Repeat("a", 115) + `","kind":"light","name":"K","reachable":true,"on":true`), no},
		{"gone with a bad id", houselink.Up, `{"type":"gone","id":"../etc"}`, no},
		{"an unknown kind", houselink.Up, thing(`"id":"fan.den","kind":"fan","name":"Den","reachable":true,"on":true`), no},
		{"a lock as a sensor", houselink.Up, thing(`"id":"lock.front_door","kind":"sensor","name":"Front","reachable":true,"reads":"open","on":false`), no},
		{"a lock as a switch", houselink.Up, thing(`"id":"lock.front_door","kind":"switch","name":"Front","reachable":true,"on":false`), no},
		{"a cover as a light", houselink.Up, thing(`"id":"cover.garage","kind":"light","name":"G","reachable":true,"on":false`), no},
		{"a switch as a washer", houselink.Up, thing(`"id":"switch.washer","kind":"washer","name":"W","reachable":true,"on":false`), no},
		{"a sensor as bins", houselink.Up, thing(`"id":"sensor.bins","kind":"bins","name":"B","reachable":true,"on":false`), no},

		// The fields every thing has.
		{"no name", houselink.Up, thing(`"id":"light.a","kind":"light","name":"","reachable":true,"on":true`), no},
		{"a name of 201 characters", houselink.Up, thing(`"id":"light.a","kind":"light","name":"` + strings.Repeat("a", 201) + `","reachable":true,"on":true`), no},
		{"no reachable", houselink.Up, thing(`"id":"light.a","kind":"light","name":"A","on":true`), no},
		{"an area id with a tab", houselink.Up, thing(`"id":"light.a","kind":"light","name":"A","area":"a\tb","reachable":true,"on":true`), no},

		// Each kind's own fields.
		{"a light with no on", houselink.Up, thing(light), no},
		{"a light with a volume", houselink.Up, thing(light + `,"on":true,"volume":5`), no},
		{"a scene with on", houselink.Up, thing(`"id":"scene.a","kind":"scene","name":"A","reachable":true,"on":true`), no},
		{"a camera with a stream address", houselink.Up, thing(`"id":"camera.a","kind":"camera","name":"A","reachable":true,"stream":"rtsp://x"`), no},
		{"a speaker at 101", houselink.Up, thing(`"id":"media_player.a","kind":"speaker","name":"A","reachable":true,"playing":true,"volume":101`), no},
		{"a speaker with a long track", houselink.Up, thing(`"id":"media_player.a","kind":"speaker","name":"A","reachable":true,"playing":true,"volume":1,"track":"` + strings.Repeat("a", 201) + `"`), no},
		{"a speaker volume of 3.5", houselink.Up, thing(`"id":"media_player.a","kind":"speaker","name":"A","reachable":true,"playing":true,"volume":3.5`), no},
		{"a lock with on", houselink.Up, thing(`"id":"lock.a","kind":"lock","name":"A","reachable":true,"on":true`), no},
		{"a climate target null while reachable", houselink.Up, thing(`"id":"climate.a","kind":"climate","name":"A","reachable":true,"target":null,"inside":66,"low":50,"high":90`), no},
		{"a climate target of 101", houselink.Up, thing(`"id":"climate.a","kind":"climate","name":"A","reachable":true,"target":101,"inside":66,"low":50,"high":90`), no},
		{"a climate inside of 151", houselink.Up, thing(`"id":"climate.a","kind":"climate","name":"A","reachable":true,"target":70,"inside":151,"low":50,"high":90`), no},
		{"a climate low of -51", houselink.Up, thing(`"id":"climate.a","kind":"climate","name":"A","reachable":true,"target":70,"inside":66,"low":-51,"high":90`), no},
		{"a climate with no high", houselink.Up, thing(`"id":"climate.a","kind":"climate","name":"A","reachable":true,"target":70,"inside":66,"low":50`), no},
		{"a vacuum in an unknown state", houselink.Up, thing(`"id":"vacuum.a","kind":"vacuum","name":"A","reachable":true,"state":"mopping","canCleanRooms":true`), no},
		{"a vacuum battery of 101", houselink.Up, thing(`"id":"vacuum.a","kind":"vacuum","name":"A","reachable":true,"state":"idle","battery":101,"canCleanRooms":true`), no},
		{"a dryer with minutes while off", houselink.Up, thing(`"id":"binary_sensor.d","kind":"dryer","name":"D","reachable":true,"on":false,"minutesLeft":5`), no},
		{"a dryer with 1001 minutes", houselink.Up, thing(`"id":"binary_sensor.d","kind":"dryer","name":"D","reachable":true,"on":true,"minutesLeft":1001`), no},
		{"a washer with minutes", houselink.Up, thing(`"id":"binary_sensor.w","kind":"washer","name":"W","reachable":true,"on":true,"minutesLeft":5`), no},
		{"a switch with no on", houselink.Up, thing(`"id":"switch.a","kind":"switch","name":"A","reachable":true`), no},
		{"a sensor with no reads", houselink.Up, thing(`"id":"sensor.a","kind":"sensor","name":"A","reachable":true,"value":1`), no},
		{"a sensor reading smoke", houselink.Up, thing(`"id":"binary_sensor.a","kind":"sensor","name":"A","reachable":true,"reads":"smoke","on":true`), no},
		{"a number sensor with on", houselink.Up, thing(`"id":"sensor.a","kind":"sensor","name":"A","reachable":true,"reads":"number","value":1,"on":true`), no},
		{"a number sensor with no value", houselink.Up, thing(`"id":"sensor.a","kind":"sensor","name":"A","reachable":true,"reads":"number"`), no},
		{"an open sensor with a value", houselink.Up, thing(`"id":"binary_sensor.a","kind":"sensor","name":"A","reachable":true,"reads":"open","on":true,"value":1`), no},
		{"a value over 1e9", houselink.Up, thing(`"id":"sensor.a","kind":"sensor","name":"A","reachable":true,"reads":"number","value":1000000001`), no},
		{"a value with 4 places", houselink.Up, thing(`"id":"sensor.a","kind":"sensor","name":"A","reachable":true,"reads":"number","value":1.2345`), no},
		{"a unit of 17 characters", houselink.Up, thing(`"id":"sensor.a","kind":"sensor","name":"A","reachable":true,"reads":"number","value":1,"unit":"` + strings.Repeat("a", 17) + `"`), no},
		{"an empty unit", houselink.Up, thing(`"id":"sensor.a","kind":"sensor","name":"A","reachable":true,"reads":"number","value":1,"unit":""`), no},

		// Commands.
		{"a command with no things", houselink.Down, `{"type":"command","id":"c-1","do":"on","things":[]}`, no},
		{"a command id of 33 characters", houselink.Down, `{"type":"command","id":"` + strings.Repeat("c", 33) + `","do":"on","things":["light.a"]}`, no},
		{"a light and a switch together", houselink.Down, `{"type":"command","id":"c-1","do":"on","things":["light.a","switch.b"]}`, no},
		{"two locks together", houselink.Down, `{"type":"command","id":"c-1","do":"lock","things":["lock.a","lock.b"]}`, no},
		{"a light twice", houselink.Down, `{"type":"command","id":"c-1","do":"on","things":["light.a","light.a"]}`, no},
		{"unlock a light", houselink.Down, `{"type":"command","id":"c-1","do":"unlock","things":["light.a"]}`, no},
		{"open a lock", houselink.Down, `{"type":"command","id":"c-1","do":"open","things":["lock.a"]}`, no},
		{"a command to a sensor", houselink.Down, `{"type":"command","id":"c-1","do":"on","things":["binary_sensor.a"]}`, no},
		{"an unknown verb", houselink.Down, `{"type":"command","id":"c-1","do":"toggle","things":["light.a"]}`, no},
		{"volume with no volume", houselink.Down, `{"type":"command","id":"c-1","do":"volume","things":["media_player.a"]}`, no},
		{"volume on play", houselink.Down, `{"type":"command","id":"c-1","do":"play","things":["media_player.a"],"volume":5}`, no},
		{"volume 101", houselink.Down, `{"type":"command","id":"c-1","do":"volume","things":["media_player.a"],"volume":101}`, no},
		{"target with no target", houselink.Down, `{"type":"command","id":"c-1","do":"target","things":["climate.a"]}`, no},
		{"target of 70.5", houselink.Down, `{"type":"command","id":"c-1","do":"target","things":["climate.a"],"target":70.5}`, no},
		{"clean with no areas", houselink.Down, `{"type":"command","id":"c-1","do":"clean","things":["vacuum.a"]}`, no},
		{"clean with empty areas", houselink.Down, `{"type":"command","id":"c-1","do":"clean","things":["vacuum.a"],"areas":[]}`, no},
		{"areas on home", houselink.Down, `{"type":"command","id":"c-1","do":"home","things":["vacuum.a"],"areas":["a"]}`, no},
		{"clean an area twice", houselink.Down, `{"type":"command","id":"c-1","do":"clean","things":["vacuum.a"],"areas":["a","a"]}`, no},
		{"a command with a pin", houselink.Down, `{"type":"command","id":"c-1","do":"unlock","things":["lock.a"],"pin":"1234"}`, no},

		// Answers.
		{"an ok answer with an error", houselink.Up, `{"type":"answer","id":"c-1","ok":true,"error":"failed"}`, no},
		{"an answer not ok with no error", houselink.Up, `{"type":"answer","id":"c-1","ok":false}`, no},
		{"an unknown answer error", houselink.Up, `{"type":"answer","id":"c-1","ok":false,"error":"broken"}`, no},
		{"a picture on a failed answer", houselink.Up, `{"type":"answer","id":"c-1","ok":false,"error":"failed","picture":"AAAA"}`, no},
		{"a picture that is not base64", houselink.Up, `{"type":"answer","id":"c-1","ok":true,"picture":"not base64!"}`, no},
		{"a picture over 2 MB", houselink.Up, bigPicture, big},
		{"a picture with a content type", houselink.Up, `{"type":"answer","id":"c-1","ok":true,"picture":"AAAA","contentType":"image/png"}`, no},

		// Facts.
		{"a next event with no offset", houselink.Down, `{"type":"facts","facts":{"nextEvent":{"at":"2027-01-03T09:00:00","title":"Swim"}}}`, no},
		{"a next event with a long title", houselink.Down, `{"type":"facts","facts":{"nextEvent":{"at":"2027-01-03T09:00:00-05:00","title":"` + strings.Repeat("a", 81) + `"}}}`, no},
		{"dinner with no title", houselink.Down, `{"type":"facts","facts":{"dinnerTonight":{"title":""}}}`, no},
		{"chores left below 0", houselink.Down, `{"type":"facts","facts":{"choresLeft":{"count":-1}}}`, no},
		{"away with no on", houselink.Down, `{"type":"facts","facts":{"away":{}}}`, no},
		{"a fact not on offer", houselink.Down, `{"type":"facts","facts":{"money":{"count":1}}}`, no},
		{"a chore's owner", houselink.Down, `{"type":"facts","facts":{"choresLeft":{"count":1,"who":"a"}}}`, no},

		// Notices, away and replies.
		{"a notice of another module", houselink.Up, `{"type":"notice","id":"h-1","notice":{"type":"chores.late","kind":"event","level":"attention","title":"T"}}`, no},
		{"a notice for a person", houselink.Up, `{"type":"notice","id":"h-1","notice":{"type":"house.bell","kind":"event","level":"attention","title":"T","personId":1}}`, no},
		{"a notice with a long title", houselink.Up, `{"type":"notice","id":"h-1","notice":{"type":"house.bell","kind":"event","level":"attention","title":"` + strings.Repeat("a", 81) + `"}}`, no},
		{"a notice of an unknown kind", houselink.Up, `{"type":"notice","id":"h-1","notice":{"type":"house.bell","kind":"forever","level":"attention","title":"T"}}`, no},
		{"a notice of an unknown level", houselink.Up, `{"type":"notice","id":"h-1","notice":{"type":"house.bell","kind":"event","level":"low","title":"T"}}`, no},
		{"a notice gone in 9 seconds", houselink.Up, `{"type":"notice","id":"h-1","notice":{"type":"house.bell","kind":"event","level":"attention","title":"T","expiresInSeconds":9}}`, no},
		{"a notice kept over a day", houselink.Up, `{"type":"notice","id":"h-1","notice":{"type":"house.bell","kind":"event","level":"attention","title":"T","expiresInSeconds":86401}}`, no},
		{"a notice with no id", houselink.Up, `{"type":"notice","id":"","notice":{"type":"house.bell","kind":"event","level":"attention","title":"T"}}`, no},
		{"away with no on", houselink.Up, `{"type":"away","id":"h-1"}`, no},
		{"away with a person", houselink.Up, `{"type":"away","id":"h-1","on":true,"personId":1}`, no},
		{"an ok reply with an error", houselink.Down, `{"type":"reply","id":"h-1","ok":true,"error":"invalid"}`, no},
		{"a reply not ok with no message", houselink.Down, `{"type":"reply","id":"h-1","ok":false,"error":"invalid"}`, no},
		{"an unknown reply error", houselink.Down, `{"type":"reply","id":"h-1","ok":false,"error":"nope","message":"No."}`, no},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			m, err := houselink.Decode([]byte(c.frame), c.from)
			var refusal *houselink.RefusalError
			if !errors.As(err, &refusal) {
				t.Fatalf("took %#v, want a refusal with %d", m, c.close)
			}
			if refusal.Close != c.close {
				t.Fatalf("closed with %d (%s), want %d", refusal.Close, refusal.Reason, c.close)
			}
			if len([]rune(refusal.Reason)) > 200 || refusal.Reason == "" {
				t.Fatalf("reason %q", refusal.Reason)
			}
		})
	}
}

func TestEncodeStampsTheTypeAndRefusesABadMessage(t *testing.T) {
	t.Parallel()
	on := true
	cases := []struct {
		name string
		m    houselink.Message
		want string
	}{
		{"gone", &houselink.Gone{ID: "light.a"}, `{"type":"gone","id":"light.a"}`},
		{"a reachable climate", &houselink.State{Thing: houselink.Thing{
			ID: "climate.a", Kind: "climate", Name: "A", Reachable: &on,
			Target: houselink.Number(0), Inside: houselink.Number(-5), Low: new(50), High: new(90),
		}}, `{"type":"state","thing":{"id":"climate.a","kind":"climate","name":"A","reachable":true,"target":0,"inside":-5,"low":50,"high":90}}`},
		{"away", &houselink.Away{ID: "h-1", On: &on}, `{"type":"away","id":"h-1","on":true}`},
		{"a bad gone", &houselink.Gone{ID: "Light A"}, ""},
		{"a light with no on", &houselink.State{Thing: houselink.Thing{ID: "light.a", Kind: "light", Name: "A", Reachable: &on}}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, err := houselink.Encode(c.m)
			if c.want == "" {
				var refusal *houselink.RefusalError
				if !errors.As(err, &refusal) {
					t.Fatalf("encoded %s, want a refusal", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Fatalf("got %s\nwant %s", got, c.want)
			}
		})
	}
}

func TestKeptName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, sent, want string
	}{
		{"as sent", "Kitchen", "Kitchen"},
		{"control and format characters dropped", "Kit\u202echen\n", "Kitchen"},
		{"cut at 80", strings.Repeat("a", 79) + " b", strings.Repeat("a", 79)},
		{"the id when nothing is left", "\u200b\t", "light.a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := (houselink.Thing{ID: "light.a", Name: c.sent}).KeptName(); got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}
