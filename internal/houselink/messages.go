package houselink

import (
	"bytes"
	"encoding/json"
)

// Message is one message of the link, either way. Decode gives back a
// pointer to one of the types below; Encode takes one.
type Message interface {
	// MessageType is the message's "type" word.
	MessageType() string
	// Direction is which way the message goes.
	Direction() Direction
	// check holds the message to its rules.
	check() *RefusalError
	// stamp writes the type word into the message before it is sent.
	stamp(word string)
}

// Head is the "type" field every message starts with. Encode fills it in.
type Head struct {
	Type string `json:"type"`
}

// stamp writes the type word.
func (h *Head) stamp(word string) { h.Type = word }

// Hello is the integration's first message: the versions it speaks (section 3).
type Hello struct {
	Head
	Protocols     []int  `json:"protocols"`
	Integration   string `json:"integration"`
	HomeAssistant string `json:"homeAssistant"`
}

// Welcome is the wall's answer to hello: the version it picked and the
// limits the integration keeps to (section 3).
type Welcome struct {
	Head
	Protocol         int    `json:"protocol"`
	Wall             string `json:"wall"`
	Limits           Limits `json:"limits"`
	DeadlineSeconds  int    `json:"deadlineSeconds"`
	HeartbeatSeconds int    `json:"heartbeatSeconds"`
}

// Error is what the wall says before it closes the link with a 4xxx code
// (section 14). Message is a plain sentence with no secret and no household
// detail.
type Error struct {
	Head
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Area is one of Home Assistant's areas (section 4).
type Area struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Snapshot is every thing the household picked and every area, once per
// link, right after welcome (section 4).
type Snapshot struct {
	Head
	Areas  []Area  `json:"areas"`
	Things []Thing `json:"things"`
}

// State is one whole thing, sent when something the wall keeps changed
// (section 5).
type State struct {
	Head
	Thing Thing `json:"thing"`
}

// Gone unpicks one thing (section 5).
type Gone struct {
	Head
	ID string `json:"id"`
}

// Areas replaces the list of areas (section 5).
type Areas struct {
	Head
	Areas []Area `json:"areas"`
}

// Command is a change the wall asks of the integration (section 6).
type Command struct {
	Head
	ID     string   `json:"id"`
	Do     string   `json:"do"`
	Things []string `json:"things"`
	Volume *int     `json:"volume,omitempty"`
	Target *int     `json:"target,omitempty"`
	Areas  []string `json:"areas,omitempty"`
}

// Answer is the integration's one answer to a command (sections 6 and 9).
type Answer struct {
	Head
	ID      string `json:"id"`
	OK      bool   `json:"ok"`
	Error   string `json:"error,omitempty"`
	Picture string `json:"picture,omitempty"`
}

// Facts is the ticked facts the bare wall may read (section 20). Facts with
// nothing in it is {}: none ticked, or none the bare wall may read.
type Facts struct {
	Head
	Facts FactList `json:"facts"`
}

// FactList is the facts on offer; an absent one is not sent.
type FactList struct {
	NextEvent     *NextEvent     `json:"nextEvent,omitempty"`
	DinnerTonight *DinnerTonight `json:"dinnerTonight,omitempty"`
	ChoresLeft    *ChoresLeft    `json:"choresLeft,omitempty"`
	Away          *AwayFact      `json:"away,omitempty"`
}

// NextEvent is the calendar's next event as the bare wall reads it.
type NextEvent struct {
	At    string `json:"at"`
	Title string `json:"title"`
}

// DinnerTonight is tonight's meal.
type DinnerTonight struct {
	Title string `json:"title"`
}

// ChoresLeft is how many of the family's chores are left today.
type ChoresLeft struct {
	Count int `json:"count"`
}

// AwayFact says whether Away is on.
type AwayFact struct {
	On *bool `json:"on"`
}

// Notice is a notice Home Assistant asks the wall to show (section 21).
type Notice struct {
	Head
	ID     string     `json:"id"`
	Notice NoticeBody `json:"notice"`
}

// NoticeBody is POST /notices' fields, narrowed: the type starts "house.",
// no person, a title of at most 80 characters.
type NoticeBody struct {
	Type             string `json:"type"`
	Subject          string `json:"subject,omitempty"`
	Kind             string `json:"kind"`
	Level            string `json:"level"`
	Title            string `json:"title"`
	Detail           string `json:"detail,omitempty"`
	Count            int    `json:"count,omitempty"`
	ExpiresInSeconds int    `json:"expiresInSeconds,omitempty"`
}

// Away asks the wall to turn Away on (section 21). Off is always refused.
type Away struct {
	Head
	ID string `json:"id"`
	On *bool  `json:"on"`
}

// Reply is the wall's answer to a notice or an away (section 21).
type Reply struct {
	Head
	ID      string `json:"id"`
	OK      bool   `json:"ok"`
	Error   string `json:"error,omitempty"`
	Message string `json:"message,omitempty"`
}

// Thing is one thing's state: the fields every thing has, then its kind's
// own (section 5). A field not in its kind's row is refused.
type Thing struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Area      string `json:"area,omitempty"`
	Reachable *bool  `json:"reachable"`

	// light, washer, dryer, bins, switch; a sensor that reads open,
	// motion or wet.
	On *bool `json:"on,omitempty"`

	// speaker
	Playing *bool   `json:"playing,omitempty"`
	Volume  *int    `json:"volume,omitempty"`
	Track   *string `json:"track,omitempty"`
	Artist  *string `json:"artist,omitempty"`

	// lock
	Locked *bool `json:"locked,omitempty"`

	// garage
	Open *bool `json:"open,omitempty"`

	// climate
	Target Reading `json:"target,omitzero"`
	Inside Reading `json:"inside,omitzero"`
	Low    *int    `json:"low,omitempty"`
	High   *int    `json:"high,omitempty"`

	// vacuum
	State         *string `json:"state,omitempty"`
	Battery       *int    `json:"battery,omitempty"`
	CanCleanRooms *bool   `json:"canCleanRooms,omitempty"`

	// dryer
	MinutesLeft *int `json:"minutesLeft,omitempty"`

	// sensor
	Reads *string  `json:"reads,omitempty"`
	Value *float64 `json:"value,omitempty"`
	Unit  *string  `json:"unit,omitempty"`
}

// Reading is a whole number that may be sent as null: a climate's target and
// inside, null only when the thing is not reachable. The zero Reading is
// absent.
type Reading struct {
	// Sent says the field was in the message, as a number or null.
	Sent bool
	// Null says it was sent as null.
	Null bool
	// Value is the number when it was sent as one.
	Value int
}

// Number is a Reading sent as n.
func Number(n int) Reading { return Reading{Sent: true, Value: n} }

// IsZero says the reading was not sent, so it is left out.
func (r Reading) IsZero() bool { return !r.Sent }

// MarshalJSON writes the number, or null.
func (r Reading) MarshalJSON() ([]byte, error) {
	if r.Null {
		return []byte("null"), nil
	}
	return json.Marshal(r.Value)
}

// UnmarshalJSON reads a whole number or null.
func (r *Reading) UnmarshalJSON(b []byte) error {
	if bytes.Equal(b, []byte("null")) {
		*r = Reading{Sent: true, Null: true}
		return nil
	}
	var n int
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*r = Reading{Sent: true, Value: n}
	return nil
}

// The type words and directions.

// MessageType is "hello".
func (*Hello) MessageType() string { return "hello" }

// Direction is up.
func (*Hello) Direction() Direction { return Up }

// MessageType is "welcome".
func (*Welcome) MessageType() string { return "welcome" }

// Direction is down.
func (*Welcome) Direction() Direction { return Down }

// MessageType is "error".
func (*Error) MessageType() string { return "error" }

// Direction is down.
func (*Error) Direction() Direction { return Down }

// MessageType is "snapshot".
func (*Snapshot) MessageType() string { return "snapshot" }

// Direction is up.
func (*Snapshot) Direction() Direction { return Up }

// MessageType is "state".
func (*State) MessageType() string { return "state" }

// Direction is up.
func (*State) Direction() Direction { return Up }

// MessageType is "gone".
func (*Gone) MessageType() string { return "gone" }

// Direction is up.
func (*Gone) Direction() Direction { return Up }

// MessageType is "areas".
func (*Areas) MessageType() string { return "areas" }

// Direction is up.
func (*Areas) Direction() Direction { return Up }

// MessageType is "command".
func (*Command) MessageType() string { return "command" }

// Direction is down.
func (*Command) Direction() Direction { return Down }

// MessageType is "answer".
func (*Answer) MessageType() string { return "answer" }

// Direction is up.
func (*Answer) Direction() Direction { return Up }

// MessageType is "facts".
func (*Facts) MessageType() string { return "facts" }

// Direction is down.
func (*Facts) Direction() Direction { return Down }

// MessageType is "notice".
func (*Notice) MessageType() string { return "notice" }

// Direction is up.
func (*Notice) Direction() Direction { return Up }

// MessageType is "away".
func (*Away) MessageType() string { return "away" }

// Direction is up.
func (*Away) Direction() Direction { return Up }

// MessageType is "reply".
func (*Reply) MessageType() string { return "reply" }

// Direction is down.
func (*Reply) Direction() Direction { return Down }

// blank is an empty message of each type word, for Decode to fill.
var blank = map[string]func() Message{
	"hello":    func() Message { return &Hello{} },
	"welcome":  func() Message { return &Welcome{} },
	"error":    func() Message { return &Error{} },
	"snapshot": func() Message { return &Snapshot{} },
	"state":    func() Message { return &State{} },
	"gone":     func() Message { return &Gone{} },
	"areas":    func() Message { return &Areas{} },
	"command":  func() Message { return &Command{} },
	"answer":   func() Message { return &Answer{} },
	"facts":    func() Message { return &Facts{} },
	"notice":   func() Message { return &Notice{} },
	"away":     func() Message { return &Away{} },
	"reply":    func() Message { return &Reply{} },
}
