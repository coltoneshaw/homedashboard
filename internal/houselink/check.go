package houselink

import (
	"encoding/base64"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The kinds of section 5.
const (
	KindLight   = "light"
	KindScene   = "scene"
	KindSpeaker = "speaker"
	KindCamera  = "camera"
	KindLock    = "lock"
	KindGarage  = "garage"
	KindClimate = "climate"
	KindVacuum  = "vacuum"
	KindWasher  = "washer"
	KindDryer   = "dryer"
	KindBins    = "bins"
	KindSwitch  = "switch"
	KindSensor  = "sensor"
)

// kindDomains is the id domains each kind allows (section 5): a lock can
// never arrive as a sensor with no PIN and no commands.
var kindDomains = map[string][]string{
	KindLight:   {"light"},
	KindScene:   {"scene"},
	KindSpeaker: {"media_player"},
	KindCamera:  {"camera"},
	KindLock:    {"lock"},
	KindGarage:  {"cover"},
	KindClimate: {"climate"},
	KindVacuum:  {"vacuum"},
	KindWasher:  {"binary_sensor"},
	KindDryer:   {"binary_sensor"},
	KindBins:    {"binary_sensor"},
	KindSwitch:  {"switch", "input_boolean"},
	KindSensor:  {"sensor", "binary_sensor"},
}

// KindAllows says whether an id with this domain may be this kind.
func KindAllows(kind, domain string) bool {
	return slices.Contains(kindDomains[kind], domain)
}

// commandKinds is the kind a command's thing is, by its id's domain. The
// washer, dryer, bins and sensors take no command.
var commandKinds = map[string]string{
	"light":         KindLight,
	"scene":         KindScene,
	"media_player":  KindSpeaker,
	"lock":          KindLock,
	"cover":         KindGarage,
	"climate":       KindClimate,
	"vacuum":        KindVacuum,
	"switch":        KindSwitch,
	"input_boolean": KindSwitch,
	"camera":        KindCamera,
}

// verbs is what each kind may be told to do (section 6).
var verbs = map[string][]string{
	KindLight:   {"on", "off"},
	KindScene:   {"run"},
	KindSpeaker: {"play", "pause", "volume"},
	KindLock:    {"lock", "unlock"},
	KindGarage:  {"open", "close"},
	KindClimate: {"target"},
	KindVacuum:  {"start", "pause", "home", "clean"},
	KindSwitch:  {"on", "off"},
	KindCamera:  {"picture"},
}

// vacuumStates is a vacuum's states (section 5).
var vacuumStates = []string{"docked", "cleaning", "paused", "returning", "idle", "error"}

// sensorReads is what a sensor reads (section 5).
var sensorReads = []string{"number", "open", "motion", "wet"}

// answerErrors is why a command did not take (section 6).
var answerErrors = []string{"unavailable", "unknown_thing", "refused", "rooms_not_matched", "late", "failed"}

// replyErrors is why the wall did not take a notice or an away (section 21).
var replyErrors = []string{"invalid", "not_allowed", "too_many"}

// The text limits, in characters.
const (
	maxVersion     = 32
	maxAreaID      = 120
	maxAreaName    = 80
	maxThingName   = 200
	maxWords       = 200
	maxUnit        = 16
	maxMessageID   = 32
	maxFactTitle   = 80
	maxNoticeTitle = 80
	maxSubject     = 120
	maxDetail      = 300
	maxChores      = 999
	maxCommanded   = 100
	maxCleanAreas  = 50
	maxSensorValue = 1e9
	maxValuePlaces = 3
)

// entityID is Home Assistant's entity id (section 5).
var entityID = regexp.MustCompile(`^[a-z_]+\.[a-z0-9_]+$`)

// noticeType is a notice type the link may raise: the house module's own.
var noticeType = regexp.MustCompile(`^house\.[a-z][a-zA-Z0-9]{0,39}$`)

// PlainText is a name or title as one line a person reads: control and
// format characters, line and paragraph separators and U+FFFD dropped,
// bytes that are not UTF-8 dropped, then trimmed. It is kit.PlainText's
// rule, kept here so the package reads no database.
func PlainText(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == utf8.RuneError || unicode.IsControl(r) ||
			unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			return -1
		}
		return r
	}, s))
}

// KeptName is the name the wall keeps for a thing: plain text, at most 80
// characters, and the id when nothing is left.
func (t Thing) KeptName() string {
	name := PlainText(t.Name)
	if r := []rune(name); len(r) > maxAreaName {
		name = strings.TrimSpace(string(r[:maxAreaName]))
	}
	if name == "" {
		return t.ID
	}
	return name
}

// Domain is the part of an entity id before the dot.
func Domain(id string) string {
	domain, _, _ := strings.Cut(id, ".")
	return domain
}

// plain says s is already plain text, not empty, and at most max characters.
func plain(s string, most int) bool {
	return s != "" && PlainText(s) == s && utf8.RuneCountInString(s) <= most
}

// upTo says s is at most max characters.
func upTo(s string, most int) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= most
}

// within says n is from lo to hi.
func within(n, lo, hi int) bool { return n >= lo && n <= hi }

// validEntity says id is an entity id of the right length.
func validEntity(id string) bool {
	return within(len(id), 3, 120) && entityID.MatchString(id)
}

func (m *Hello) check() *RefusalError {
	if !within(len(m.Protocols), 1, 8) {
		return notProtocol("Hello names 1 to 8 versions.")
	}
	for _, p := range m.Protocols {
		if !within(p, 1, 1000) {
			return notProtocol("A version is a whole number from 1 to 1000.")
		}
	}
	if !plain(m.Integration, maxVersion) || !plain(m.HomeAssistant, maxVersion) {
		return notProtocol("A version string is 1 to 32 characters of plain text.")
	}
	return nil
}

func (m *Welcome) check() *RefusalError {
	if !within(m.Protocol, 1, 1000) || !plain(m.Wall, maxVersion) {
		return notProtocol("Welcome needs a version and the wall's version.")
	}
	l := m.Limits
	for _, n := range []int{
		l.FrameBytes, l.SnapshotBytes, l.PictureBytes, l.PictureFrameBytes,
		l.Things, l.Areas, l.StatesPerSecond, l.StatesBurst, m.DeadlineSeconds, m.HeartbeatSeconds,
	} {
		if n < 1 {
			return notProtocol("Welcome needs every limit.")
		}
	}
	return nil
}

func (m *Error) check() *RefusalError {
	if _, ok := errorCodes[m.Code]; !ok {
		return notProtocol("The error code is unknown.")
	}
	if !plain(m.Message, maxWords) {
		return notProtocol("An error's message is 1 to 200 characters of plain text.")
	}
	return nil
}

func (m *Snapshot) check() *RefusalError {
	if r := checkAreas(m.Areas); r != nil {
		return r
	}
	if m.Things == nil {
		return notProtocol("A snapshot needs its things.")
	}
	if len(m.Things) > MaxThings {
		return tooBig("A snapshot holds at most 500 things.")
	}
	seen := make(map[string]bool, len(m.Things))
	picked := map[string]bool{}
	for i := range m.Things {
		t := &m.Things[i]
		if r := t.check(); r != nil {
			return r
		}
		if seen[t.ID] {
			return notProtocol("A snapshot names a thing twice.")
		}
		seen[t.ID] = true
		switch t.Kind {
		case KindWasher, KindDryer, KindBins:
			if picked[t.Kind] {
				return notProtocol("A snapshot holds one washer, one dryer and one bins at most.")
			}
			picked[t.Kind] = true
		}
	}
	return nil
}

func (m *State) check() *RefusalError { return m.Thing.check() }

func (m *Gone) check() *RefusalError {
	if !validEntity(m.ID) {
		return notProtocol("A thing's id is not an entity id.")
	}
	return nil
}

func (m *Areas) check() *RefusalError { return checkAreas(m.Areas) }

// checkAreas holds a list of areas to section 4.
func checkAreas(areas []Area) *RefusalError {
	if areas == nil {
		return notProtocol("The areas are missing.")
	}
	if len(areas) > MaxAreas {
		return tooBig("At most 200 areas.")
	}
	seen := make(map[string]bool, len(areas))
	for _, a := range areas {
		if !plain(a.ID, maxAreaID) {
			return notProtocol("An area's id is 1 to 120 characters of plain text.")
		}
		if name := PlainText(a.Name); name == "" || utf8.RuneCountInString(name) > maxAreaName {
			return notProtocol("An area's name is 1 to 80 characters of plain text.")
		}
		if seen[a.ID] {
			return notProtocol("An area is named twice.")
		}
		seen[a.ID] = true
	}
	return nil
}

// fields is a kind's own fields: those it must send and those it may.
type fields struct {
	must, may []string
}

// kindFields is each kind's row of section 5. A sensor's depends on what it
// reads, so it is in sensorFields.
var kindFields = map[string]fields{
	KindLight:   {must: []string{"on"}},
	KindScene:   {},
	KindSpeaker: {must: []string{"playing", "volume"}, may: []string{"track", "artist"}},
	KindCamera:  {},
	KindLock:    {must: []string{"locked"}},
	KindGarage:  {must: []string{"open"}},
	KindClimate: {must: []string{"target", "inside", "low", "high"}},
	KindVacuum:  {must: []string{"state", "canCleanRooms"}, may: []string{"battery"}},
	KindWasher:  {must: []string{"on"}},
	KindDryer:   {must: []string{"on"}, may: []string{"minutesLeft"}},
	KindBins:    {must: []string{"on"}},
	KindSwitch:  {must: []string{"on"}},
}

// sensorFields is a sensor's fields, by what it reads.
func sensorFields(reads string) fields {
	if reads == "number" {
		return fields{must: []string{"reads", "value"}, may: []string{"unit"}}
	}
	return fields{must: []string{"reads", "on"}}
}

// sent is the kind fields a thing carries.
func (t *Thing) sent() []string {
	var out []string
	add := func(name string, in bool) {
		if in {
			out = append(out, name)
		}
	}
	add("on", t.On != nil)
	add("playing", t.Playing != nil)
	add("volume", t.Volume != nil)
	add("track", t.Track != nil)
	add("artist", t.Artist != nil)
	add("locked", t.Locked != nil)
	add("open", t.Open != nil)
	add("target", t.Target.Sent)
	add("inside", t.Inside.Sent)
	add("low", t.Low != nil)
	add("high", t.High != nil)
	add("state", t.State != nil)
	add("battery", t.Battery != nil)
	add("canCleanRooms", t.CanCleanRooms != nil)
	add("minutesLeft", t.MinutesLeft != nil)
	add("reads", t.Reads != nil)
	add("value", t.Value != nil)
	add("unit", t.Unit != nil)
	return out
}

func (t *Thing) check() *RefusalError {
	if !validEntity(t.ID) {
		return notProtocol("A thing's id is not an entity id.")
	}
	want, known := kindFields[t.Kind]
	if t.Kind == KindSensor {
		if t.Reads == nil || !slices.Contains(sensorReads, *t.Reads) {
			return notProtocol("A sensor reads number, open, motion or wet.")
		}
		want, known = sensorFields(*t.Reads), true
	}
	if !known {
		return notProtocol("The kind is unknown.")
	}
	if !KindAllows(t.Kind, Domain(t.ID)) {
		return notProtocol("A thing's kind does not match its id.")
	}
	if n := utf8.RuneCountInString(t.Name); n < 1 || n > maxThingName || !utf8.ValidString(t.Name) {
		return notProtocol("A thing's name is 1 to 200 characters.")
	}
	if t.Area != "" && !plain(t.Area, maxAreaID) {
		return notProtocol("An area's id is 1 to 120 characters of plain text.")
	}
	if t.Reachable == nil {
		return notProtocol("A thing says whether it is reachable.")
	}
	sent := t.sent()
	for _, f := range sent {
		if !slices.Contains(want.must, f) && !slices.Contains(want.may, f) {
			return notProtocol("A field is not its kind's.")
		}
	}
	for _, f := range want.must {
		if !slices.Contains(sent, f) {
			return notProtocol("A field its kind needs is missing.")
		}
	}
	return t.checkValues()
}

// checkValues holds the kind fields a thing sent to their ranges.
func (t *Thing) checkValues() *RefusalError {
	reachable := *t.Reachable
	switch {
	case t.Volume != nil && !within(*t.Volume, 0, 100):
		return notProtocol("A volume is 0 to 100.")
	case t.Track != nil && !upTo(*t.Track, maxWords), t.Artist != nil && !upTo(*t.Artist, maxWords):
		return notProtocol("A track or artist is at most 200 characters.")
	case !readingOK(t.Target, 0, 100, reachable), !readingOK(t.Inside, -50, 150, reachable):
		return notProtocol("A target is 0 to 100 and inside -50 to 150, null only when not reachable.")
	case t.Low != nil && !within(*t.Low, -50, 150), t.High != nil && !within(*t.High, -50, 150):
		return notProtocol("Low and high are -50 to 150.")
	case t.State != nil && !slices.Contains(vacuumStates, *t.State):
		return notProtocol("The vacuum's state is unknown.")
	case t.Battery != nil && !within(*t.Battery, 0, 100):
		return notProtocol("A battery is 0 to 100.")
	case t.MinutesLeft != nil && (!within(*t.MinutesLeft, 0, 1000) || !*t.On):
		return notProtocol("Minutes left is 0 to 1000, and only while on.")
	case t.Value != nil && !valueOK(*t.Value):
		return notProtocol("A sensor's value is -1e9 to 1e9, at most 3 places.")
	case t.Unit != nil && !plain(*t.Unit, maxUnit):
		return notProtocol("A unit is 1 to 16 characters of plain text.")
	}
	return nil
}

// readingOK says a climate reading is in range, or null while unreachable.
func readingOK(r Reading, lo, hi int, reachable bool) bool {
	if !r.Sent {
		return true
	}
	if r.Null {
		return !reachable
	}
	return within(r.Value, lo, hi)
}

// valueOK says a sensor's number is in range with at most 3 places.
func valueOK(v float64) bool {
	if math.IsNaN(v) || math.Abs(v) > maxSensorValue {
		return false
	}
	s := strconv.FormatFloat(v, 'f', -1, 64)
	_, places, _ := strings.Cut(s, ".")
	return len(places) <= maxValuePlaces
}

func (m *Command) check() *RefusalError {
	if !plain(m.ID, maxMessageID) {
		return notProtocol("A command's id is 1 to 32 characters of plain text.")
	}
	if !within(len(m.Things), 1, maxCommanded) {
		return notProtocol("A command names 1 to 100 things.")
	}
	kind := ""
	seen := make(map[string]bool, len(m.Things))
	for _, id := range m.Things {
		if !validEntity(id) {
			return notProtocol("A thing's id is not an entity id.")
		}
		k, ok := commandKinds[Domain(id)]
		if !ok || (kind != "" && k != kind) {
			return notProtocol("A command's things are all of one kind that takes commands.")
		}
		kind = k
		if seen[id] {
			return notProtocol("A command names a thing twice.")
		}
		seen[id] = true
	}
	if len(m.Things) > 1 && kind != KindLight {
		return notProtocol("Only a room's lights are sent together.")
	}
	if !slices.Contains(verbs[kind], m.Do) {
		return notProtocol("That verb is not for that kind.")
	}
	if (m.Do == "volume") != (m.Volume != nil) || (m.Volume != nil && !within(*m.Volume, 0, 100)) {
		return notProtocol("Volume comes only with the volume verb, 0 to 100.")
	}
	if (m.Do == "target") != (m.Target != nil) || (m.Target != nil && !within(*m.Target, 0, 100)) {
		return notProtocol("Target comes only with the target verb, 0 to 100.")
	}
	if (m.Do == "clean") != (m.Areas != nil) {
		return notProtocol("Areas come only with the clean verb.")
	}
	if m.Areas != nil {
		if !within(len(m.Areas), 1, maxCleanAreas) {
			return notProtocol("Clean names 1 to 50 areas.")
		}
		for i, a := range m.Areas {
			if !plain(a, maxAreaID) || slices.Contains(m.Areas[:i], a) {
				return notProtocol("Clean names each area once, by its id.")
			}
		}
	}
	return nil
}

func (m *Answer) check() *RefusalError {
	if !plain(m.ID, maxMessageID) {
		return notProtocol("An answer's id is 1 to 32 characters of plain text.")
	}
	if m.OK == (m.Error != "") {
		return notProtocol("An answer is ok, or has an error.")
	}
	if m.Error != "" && !slices.Contains(answerErrors, m.Error) {
		return notProtocol("The answer's error is unknown.")
	}
	if m.Picture == "" {
		return nil
	}
	if !m.OK {
		return notProtocol("Only an ok answer carries a picture.")
	}
	if base64.StdEncoding.DecodedLen(len(m.Picture)) > PictureBytes+2 {
		return tooBig("A picture is at most 2 MB.")
	}
	b, err := base64.StdEncoding.DecodeString(m.Picture)
	if err != nil {
		return notProtocol("A picture is base64.")
	}
	if len(b) > PictureBytes {
		return tooBig("A picture is at most 2 MB.")
	}
	return nil
}

func (m *Facts) check() *RefusalError {
	f := m.Facts
	if e := f.NextEvent; e != nil {
		if _, err := time.Parse(time.RFC3339, e.At); err != nil || !plain(e.Title, maxFactTitle) {
			return notProtocol("The next event is a time with its offset and a title of at most 80 characters.")
		}
	}
	if d := f.DinnerTonight; d != nil && !plain(d.Title, maxFactTitle) {
		return notProtocol("Dinner's title is at most 80 characters.")
	}
	if c := f.ChoresLeft; c != nil && !within(c.Count, 0, maxChores) {
		return notProtocol("Chores left is 0 to 999.")
	}
	if a := f.Away; a != nil && a.On == nil {
		return notProtocol("Away says on or off.")
	}
	return nil
}

func (m *Notice) check() *RefusalError {
	n := m.Notice
	switch {
	case !plain(m.ID, maxMessageID):
		return notProtocol("A notice's id is 1 to 32 characters of plain text.")
	case !noticeType.MatchString(n.Type):
		return notProtocol("A notice's type starts with house.")
	case n.Kind != "standing" && n.Kind != "event":
		return notProtocol("A notice is standing or an event.")
	case n.Level != "attention" && n.Level != "urgent":
		return notProtocol("A notice's level is attention or urgent.")
	case !plain(n.Title, maxNoticeTitle):
		return notProtocol("A notice's title is 1 to 80 characters of plain text.")
	case !upTo(n.Subject, maxSubject), !upTo(n.Detail, maxDetail):
		return notProtocol("A notice's subject or detail is too long.")
	case !within(n.Count, 0, maxChores):
		return notProtocol("A notice's count is 0 to 999.")
	case n.ExpiresInSeconds != 0 && !within(n.ExpiresInSeconds, 10, 86400):
		return notProtocol("A notice expires in 10 to 86400 seconds.")
	}
	return nil
}

func (m *Away) check() *RefusalError {
	if !plain(m.ID, maxMessageID) || m.On == nil {
		return notProtocol("Away has an id and says on or off.")
	}
	return nil
}

func (m *Reply) check() *RefusalError {
	if !plain(m.ID, maxMessageID) {
		return notProtocol("A reply's id is 1 to 32 characters of plain text.")
	}
	if m.OK {
		if m.Error != "" || m.Message != "" {
			return notProtocol("An ok reply has no error.")
		}
		return nil
	}
	if !slices.Contains(replyErrors, m.Error) || !plain(m.Message, maxWords) {
		return notProtocol("A reply that is not ok has a known error and a message.")
	}
	return nil
}
