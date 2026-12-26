// Package voice is Talk: a typed sentence becomes things to add, shown to the
// person once, and added when they agree. It places groceries and to-dos
// with a small grammar (grammar.go). POST /voice/listen hears a recorded
// sentence through the in-house hearing service (integration "hear") and
// answers only the words; the screen places them with POST /voice/hear.
//
// A typed sentence is read by the in-house reader (integration "read",
// reader.go) when it is set up, and by the grammar only when it is not. The
// reader sees the family as P1..Pn, never their names, answers in a fixed
// shape, and what it says is checked again: a person must be one it was
// given, an amount one the sentence said. One sentence is read at a time.
//
// What it never does: it never writes the sentence to the database, the
// disk, a log, an audit note or an error. POST /voice/hear is kit.Reads and
// kit.EvenLocked, as reading aloud is: it keeps nothing, tells nothing and
// records nothing, so a child on a locked wall may use it (the owner's word,
// q464). POST /voice/confirm is an ordinary write: a locked screen gets 423
// and the PIN prompt, and each kept item is added by the module that owns
// its kind (home.Sayable), in that module's own context, so who may add it,
// its row, its line in the person's log and the module named on that line are
// the owner's. What the sentence said is trusted by nobody: the confirm
// carries the items themselves and each is checked again.
//
// POST /voice/listen is kit.EvenLocked too (the owner's word, q654): a locked
// wall can listen and a PIN confirms. It is let through only because hearing
// is in-house: listen refuses to send a recording to an integration that is
// not InHouse, and the platform dials one only on this network. The recording
// and the words are kept nowhere.
//
// The module starts off (modules.Module.StartsOff).
package voice

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// ID is the module's key and its topic.
const ID = "voice"

const (
	// hearPerMinute and listenPerMinute are how many sentences one screen may
	// have placed in a minute, typed and spoken, counted apart. They are in
	// memory per copy, as reading aloud's is: a guard, not a count.
	hearPerMinute   = 12
	listenPerMinute = 6
	// maxText is the longest sentence, in characters.
	maxText = 600
	// maxValue is the longest field value a confirm may carry.
	maxValue = 200

	sayNoScreen = "Talk is for the wall and the screens in the house."
	sayBusy     = "That is a lot of talking. Try again in a minute."
	sayEmpty    = "There is nothing to place."
	sayOff      = "That is switched off."
	sayFailed   = "That did not work."
	typeBusy    = "voice_busy"
)

// Service is the Talk module.
type Service struct {
	deps home.Deps

	mu    sync.Mutex
	asked map[string]map[int64][]time.Time // by route, then enrolled screen, within the last minute
	// slots is how many recordings are being heard at once, in this copy.
	slots chan struct{}
	// reading holds the one sentence the reader reads at a time, in this copy.
	reading chan struct{}
	// readFor is how long the reader has to answer one sentence.
	readFor time.Duration
	// primeFor is how long the re-prime after an answer may take.
	primeFor time.Duration

	// primeWait is how long a sentence waits for the first prime.
	primeWait time.Duration
	// warmMu guards the first prime after start (warm.go): whether it is
	// done, how to stop the one in flight and whether a sentence waits for it.
	warmMu   sync.Mutex
	warmed   bool
	stopWarm context.CancelFunc
	warmDone chan struct{}
	queued   bool
}

// New builds the service.
func New(deps home.Deps) *Service {
	return &Service{
		deps: deps, asked: map[string]map[int64][]time.Time{},
		slots: make(chan struct{}, atOnce), reading: make(chan struct{}, 1), readFor: readFor, primeFor: primeFor, primeWait: primeWait,
	}
}

// Routes are the module's three endpoints.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("hear-voice", http.MethodPost, "/voice/hear", "Place a typed sentence", "Voice", auth.CapWall,
		kit.EvenLocked(),
		kit.Reads("placing a sentence changes nothing: the sentence and what was made of it are kept nowhere, so it is not in the log either"),
		kit.Describe("Answers the things the sentence asked for (groceries and to-dos) and the parts it could not place. Nothing is "+
			"added. For an enrolled screen only, a locked one too. 429 `voice_busy` (twelve a minute for a screen, or the reader is busy) with `Retry-After`. "+
			"When the in-house reader is set up it reads the sentence (`placedBy` reader); otherwise the rules place it (`placedBy` rules). "+
			"503 `voice_reader_down`, `voice_reader_slow` or `voice_reader_cut` when the reader fails; 422 `voice_not_understood` when it placed nothing. "+
			"A kind whose module is off is not proposed. The sentence is never logged or stored.")), s.hear)
	huma.Register(api, kit.Op("confirm-voice", http.MethodPost, "/voice/confirm", "Add what was kept", "Voice", auth.CapWall,
		kit.Touches("meals", "today", "me", "todos", "people"),
		kit.Describe("Each kept item is added by the module that owns its kind, as the person signed in, with the same checks "+
			"as that module's own endpoint: a kid cannot add a to-do for a sibling. Answers 200 with a result for each, in order: "+
			"one refused does not undo the others. A locked screen answers 423 first, as for any change.")), s.confirm)
	s.listenRoute(api)
}

type hearInput struct{ Body wire.VoiceHear }

type hearOutput struct{ Body wire.VoiceProposal }

func (s *Service) hear(ctx context.Context, in *hearInput) (*hearOutput, error) {
	p := auth.From(ctx)
	if p.DeviceID == 0 || p.Kind == auth.KindService || p.Kind == auth.KindSSO {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Forbidden(sayNoScreen))
	}
	text := kit.PlainTextMax(spaced(in.Body.Text), maxText)
	if text == "" {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid(sayEmpty))
	}
	if wait, ok := s.take("hear", p.DeviceID, hearPerMinute); !ok {
		return nil, kit.Fail(ctx, s.deps.Log, kit.TryLaterAs(typeBusy, sayBusy, wait))
	}
	out, err := s.hearOne(ctx, p, text)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &hearOutput{Body: out}, nil
}

// hearOne places a typed sentence: by the in-house reader when it is set up,
// by the rules only when it is not. A reader that fails is an error, never a
// quiet turn to the rules.
func (s *Service) hearOne(ctx context.Context, p auth.Principal, text string) (wire.VoiceProposal, error) {
	conn, err := kit.Connect(ctx, s.deps, ReadKey)
	if errors.Is(err, outside.ErrNotConfigured) {
		return s.place(ctx, p, text)
	}
	if err != nil {
		return wire.VoiceProposal{}, err
	}
	family, on, err := s.lookups(ctx)
	if err != nil {
		return wire.VoiceProposal{}, err
	}
	items, unclear, err := s.read(ctx, conn, p, text, family)
	if err != nil {
		return wire.VoiceProposal{}, err
	}
	return propose(items, unclear, on, placedReader), nil
}

// place makes a cleaned sentence into the things it asks for by the rules,
// leaving out a kind whose module is off.
func (s *Service) place(ctx context.Context, p auth.Principal, text string) (wire.VoiceProposal, error) {
	family, on, err := s.lookups(ctx)
	if err != nil {
		return wire.VoiceProposal{}, err
	}
	items, unclear := parse(text, p.PersonID, family)
	return propose(items, unclear, on, placedRules), nil
}

// lookups reads the family and the kinds whose module is on.
func (s *Service) lookups(ctx context.Context) ([]person, map[string]bool, error) {
	people, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return nil, nil, err
	}
	family := make([]person, 0, len(people))
	for i := range people {
		family = append(family, person{ID: people[i].ID, Name: people[i].Name})
	}
	live, err := home.LiveSayings(ctx, s.deps)
	if err != nil {
		return nil, nil, err
	}
	on := map[string]bool{}
	for i := range live {
		on[live[i].Kind] = true
	}
	return family, on, nil
}

// propose turns placed items into the answer, a kind whose module is off
// going to the parts not placed.
func propose(items []item, unclear []string, on map[string]bool, by string) wire.VoiceProposal {
	out := wire.VoiceProposal{Items: make([]wire.VoiceItem, 0, len(items)), Unclear: unclear, PlacedBy: by}
	if out.Unclear == nil {
		out.Unclear = []string{}
	}
	for _, it := range items {
		if !on[it.Kind] {
			out.Unclear = append(out.Unclear, sayOff+" "+it.Summary)
			continue
		}
		v := wire.VoiceItem{Kind: it.Kind, Summary: it.Summary, Fields: it.Fields, IsSure: !it.IsGuess}
		if it.Guessed != nil {
			v.Guessed = []wire.VoiceGuess{{Field: "personId", Heard: it.Guessed.Heard, Name: it.Guessed.Name}}
		}
		out.Items = append(out.Items, v)
	}
	return out
}

type confirmInput struct{ Body wire.VoiceConfirm }

type confirmOutput struct{ Body wire.VoiceConfirmed }

func (s *Service) confirm(ctx context.Context, in *confirmInput) (*confirmOutput, error) {
	if len(in.Body.Items) == 0 {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("Keep at least one."))
	}
	live, err := home.LiveSayings(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	byKind := map[string]home.Saying{}
	for i := range live {
		byKind[live[i].Kind] = live[i]
	}
	out := wire.VoiceConfirmed{Results: make([]wire.VoiceResult, 0, len(in.Body.Items))}
	for _, item := range in.Body.Items {
		out.Results = append(out.Results, s.addOne(ctx, byKind, item))
	}
	return &confirmOutput{Body: out}, nil
}

// addOne adds one kept item through its module's own saying, in that module's
// log context, and tells the screens only if it succeeded.
func (s *Service) addOne(ctx context.Context, byKind map[string]home.Saying, item wire.VoiceSaid) wire.VoiceResult {
	res := wire.VoiceResult{Kind: item.Kind}
	say, ok := byKind[item.Kind]
	if !ok {
		res.Message = sayOff
		return res
	}
	fields := make(map[string]string, len(item.Fields))
	for k, v := range item.Fields {
		if len([]rune(v)) > maxValue {
			res.Message = "That is too long."
			return res
		}
		fields[k] = v
	}
	summary, err := kit.AddSaid(ctx, say, fields)
	if err != nil {
		res.Message = kit.SentenceOf(ctx, err)
		if res.Message == sayFailed {
			// What failed, never the words: the error is the module's and a
			// sentence is a person's.
			kit.Log(ctx, s.deps.Log).Error("voice: an add failed", "kind", item.Kind, "module", say.Module)
		}
		return res
	}
	if s.deps.Bus != nil {
		s.deps.Bus.Publish(ctx, events.Event{Type: say.Event, Topics: say.Topics})
	}
	res.IsDone = true
	res.Message = added(item.Kind, summary)
	return res
}

// added is the sentence for a thing that was added: what the module said it
// made, in the house's words for where it went.
func added(kind, summary string) string {
	if kind == kindGrocery {
		return "Added " + summary + " to the groceries"
	}
	return "Added the to-do " + summary
}

// take lets one sentence be placed for a screen on a route, or says how long
// to wait. Each route counts apart, up to limit a minute.
func (s *Service) take(route string, screen int64, limit int) (time.Duration, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.deps.Clock.Now()
	asked := s.asked[route]
	if asked == nil {
		asked = map[int64][]time.Time{}
		s.asked[route] = asked
	}
	for id, times := range asked {
		if len(times) == 0 || now.Sub(times[len(times)-1]) >= time.Minute {
			delete(asked, id)
		}
	}
	recent := asked[screen]
	for len(recent) > 0 && now.Sub(recent[0]) >= time.Minute {
		recent = recent[1:]
	}
	if len(recent) >= limit {
		asked[screen] = recent
		return time.Minute - now.Sub(recent[0]), false
	}
	asked[screen] = append(recent, now)
	return 0, true
}

// spaced turns a line break or a tab into a space and collapses a run of
// spaces to one.
func spaced(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || r == '\u2028' || r == '\u2029'
	}), " ")
}
