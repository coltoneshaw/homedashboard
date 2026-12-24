package speech

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The problem types a screen tells apart, and the sentences it may show. None
// raises a notice or a toast: the page stays quiet and stops its icon.
const (
	typeQuiet = "speech_quiet"
	typeBusy  = "speech_busy"
	typeDown  = "speech_down"

	sayQuiet   = "It is quiet time."
	sayBusy    = "That is a lot of reading. Try again in a minute."
	sayDown    = "Reading aloud is not working right now."
	sayNotSet  = "Reading aloud is not set up."
	sayNoToken = "Reading aloud is for the wall and the screens in the house."
	sayEmpty   = "There is nothing to read."
)

// Routes is the module's one endpoint.
//
// Say is the one write a locked screen takes that is not signing in or out
// (kit.EvenLocked): a child on a locked wall must be able to tap Read, and a
// PIN pad must never open for it. It is let through because it changes
// nothing: it writes no row, tells no topic and records no line (kit.Reads, a
// test holds it). The owner said so on 24 December; CLAUDE.md names it.
func (s *Service) Routes(api huma.API) {
	op := kit.Op("say", http.MethodPost, "/speech/say", "Say a sentence aloud", "Speech", auth.CapWall,
		kit.EvenLocked(),
		kit.Reads("saying a sentence changes nothing, and the sentence is kept nowhere, so it is not in the log either"),
		kit.Describe("Answers the sentence as `audio/wav` (16-bit mono PCM), `Cache-Control: no-store`. "+
			"It is a POST so the sentence is not in a URL or an access log. For an enrolled screen only: a wall, a kid or a parent "+
			"signed in on one, a locked screen too (nothing is changed). A service token, and anyone signed in through the proxy "+
			"on no enrolled screen, get 403. "+
			"404 when reading aloud is off or the service is not set up. 409 `speech_quiet` inside the wall's quiet hours for sounds. "+
			"429 `speech_busy` (six a minute for a screen, two at once) with `Retry-After`. 503 `speech_down` when the service does "+
			"not answer. 422 for text that is empty once cleaned or over 160 characters. The sentence, a hash of it and the audio are "+
			"never logged or stored; the server keeps the last 64 answers in memory for a day."))
	// Bytes, not JSON: the page decodes them with Web Audio, so there is no
	// address for an element to link to.
	op.Responses = map[string]*huma.Response{
		"200": {Description: "The sentence, spoken", Content: map[string]*huma.MediaType{
			contentType: {Schema: &huma.Schema{Type: "string", Format: "binary"}},
		}},
	}
	op.Errors = []int{http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusTooManyRequests, http.StatusServiceUnavailable}
	huma.Register(api, op, s.say)
}

type sayInput struct {
	Body wire.SpeechSay
}

type sayOutput struct {
	ContentType  string `header:"Content-Type"`
	CacheControl string `header:"Cache-Control"`
	NoSniff      string `header:"X-Content-Type-Options"`
	Body         []byte
}

func (s *Service) say(ctx context.Context, in *sayInput) (*sayOutput, error) {
	// Who: an enrolled screen, which is a device with or without a person
	// signed in on it. A service token has no screen to speak from and a
	// proxy sign-in on a laptop has no speakers the house chose; neither is
	// let burn the engine's time.
	p := auth.From(ctx)
	if p.DeviceID == 0 || p.Kind == auth.KindService || p.Kind == auth.KindSSO {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Forbidden(sayNoToken))
	}
	text := kit.PlainTextMax(spaced(in.Body.Text), maxText)
	if text == "" {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid(sayEmpty))
	}
	conn, err := kit.Connect(ctx, s.deps, Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, s.refusal(ctx, err))
	}
	if s.deps.Src != nil && s.deps.Src.Quiet != nil {
		quiet, err := s.deps.Src.Quiet.QuietNow(ctx)
		if err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
		if quiet {
			return nil, kit.Fail(ctx, s.deps.Log, kit.RefuseAs(typeQuiet, sayQuiet))
		}
	}
	k := keyOf(s.engine.name(), conn.Setting("voice"), text)
	if data, ok := s.cache.get(k); ok {
		return answer(data), nil
	}
	if wait, ok := s.limits.take(p.DeviceID); !ok {
		return nil, kit.Fail(ctx, s.deps.Log, kit.TryLaterAs(typeBusy, sayBusy, wait))
	}
	defer s.limits.release()
	data, err := s.engine.speak(ctx, conn, text)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, s.refusal(ctx, err))
	}
	s.cache.put(k, data)
	return answer(data), nil
}

// spaced turns a line break or a tab into a space and collapses a run of
// spaces to one, so cleaning (which deletes control characters) never joins
// two words.
func spaced(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || r == '\u2028' || r == '\u2029'
	}), " ")
}

// maxText is the longest sentence, in characters.
const maxText = 160

func answer(data []byte) *sayOutput {
	return &sayOutput{ContentType: contentType, CacheControl: noStore, NoSniff: "nosniff", Body: data}
}

// refusal turns what went wrong into the sentence a screen may show. Nothing
// the service said, its address or the sentence is in what is logged or sent.
func (s *Service) refusal(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, outside.ErrNotConfigured):
		return kit.Missing(sayNotSet)
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return err
	case errors.Is(err, outside.ErrRefused), errors.Is(err, outside.ErrRevoked), errors.Is(err, outside.ErrUnreachable):
		why := "no answer"
		if status := outside.StatusOf(err); status != 0 {
			why = "the service answered " + strconv.Itoa(status)
		}
		kit.Log(ctx, s.deps.Log).WarnContext(ctx, "speech: the service did not make the audio", "why", why)
		return kit.Unavailable(typeDown, sayDown, err)
	}
	return err
}
