package voice

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"mime/multipart"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Key is the hearing service's integration key.
const Key = "hear"

const (
	// DefaultAddress is where the compose profile `hear` answers.
	DefaultAddress = "http://hear:8080"
	// StandInAddress is the address the stand-in takes over.
	StandInAddress = "http://hear.stand-in"
	pingEvery      = 5 * time.Minute
	// pingRetry is the first wait after a failed ping, so that Talk is back
	// soon after a service that starts slower than the server.
	pingRetry = 10 * time.Second

	// atOnce is how many recordings this copy hears at the same time.
	atOnce = 2
	// sampleRate, the one channel and 16-bit samples are the only audio taken.
	sampleRate = 16000
	headerLen  = 44
	// maxAudio is 15 seconds of samples; minAudio is 0.3 seconds.
	maxAudio = 15 * sampleRate * 2
	minAudio = sampleRate * 2 * 3 / 10
	// maxBody is the largest request: 15 seconds, its header and room to spare.
	maxBody = 491520
	// quiet is the loudness (root mean square) below which nothing was said.
	quiet = 100
	// hearFor is how long the service has to answer.
	hearFor = 20 * time.Second

	typeOff     = "voice_hearing_off"
	typeLong    = "voice_too_long"
	typeAudio   = "voice_bad_audio"
	typeNothing = "voice_nothing_heard"
	typeDown    = "voice_hearing_down"

	sayHearingOff = "Talk cannot hear yet."
	sayTooLong    = "That was too long. Say it in a shorter go."
	sayBadAudio   = "That recording could not be heard."
	sayNothing    = "Nothing was heard."
	sayDown       = "Talk cannot hear right now."
)

// StandIn is how the platform reroutes the hearing service to its stand-in
// (internal/mock/hear). It has no secret.
var StandIn = home.StandIn{
	Key: Key, Name: "Hearing", Made: "words", Variable: "MOCK_HEAR_URL",
	Routes: []home.StandInRoute{{From: StandInAddress}},
}

// Integrations is the hearing service Talk sends a recording to. It is
// in-house: the platform dials it only on this network, through no proxy.
func (s *Service) Integrations() []home.Integration {
	address := home.Field{
		Key: "address", Label: "Hearing service address", Required: true, Address: true,
		Help: "Where the hearing service answers. The compose profile `hear` answers at " + DefaultAddress + ". Talk cannot hear until it is set. It must be on this network. Only you can set it: the server will call it.",
	}
	if s.deps.Outside.Rerouted(StandInAddress) {
		address.Default = StandInAddress
	}
	return []home.Integration{{
		Key:     Key,
		Name:    "Hearing",
		Detail:  "Turns what someone says to Talk into words. It runs in the house; nothing is sent out, and the recording is kept nowhere.",
		Fields:  []home.Field{address},
		StandIn: &StandIn,
		InHouse: true,
		Check:   s.ping,
		Sync:    &home.Sync{Every: pingEvery, RetryAfter: pingRetry, Run: s.pingSync},
	}, s.readIntegration()}
}

// ping asks the service whether it is there.
func (s *Service) ping(ctx context.Context, conn *outside.Conn) error {
	if _, err := conn.Bytes(ctx, outside.Call{URL: conn.Setting("address") + "/health"}); err != nil {
		return fmt.Errorf("voice: health: %w", err)
	}
	return nil
}

// pingSync is the sync: it reads nothing, so the integration's state is fresh.
func (s *Service) pingSync(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
	return home.SyncReport{}, s.ping(ctx, conn)
}

func (s *Service) listenRoute(api huma.API) {
	op := kit.Op("listen-voice", http.MethodPost, "/voice/listen", "Hear a recorded sentence", "Voice", auth.CapWall,
		kit.EvenLocked(),
		kit.Reads("hearing a sentence changes nothing: the recording and the words are kept nowhere, so it is not in the log either"),
		kit.Describe("Sends the recording to the in-house hearing service and answers the words heard, `{heard}`. "+
			"Nothing is placed or added: the screen sends the words to `POST /voice/hear`. The body is `audio/wav`: 16 kHz, mono, 16-bit PCM, at most 15 seconds. "+
			"For an enrolled screen only, a locked one too. 404 `voice_hearing_off` when hearing is not set up or not on. "+
			"413 `voice_too_long` over 15 seconds. 415 `voice_bad_audio` for any other audio. 422 `voice_nothing_heard` when it is "+
			"too short, silent or no words came back. 429 `voice_busy` (six a minute for a screen, two at once) "+
			"with `Retry-After`. 503 `voice_hearing_down` when the service does not answer. The recording and the words are never "+
			"logged or stored."),
		func(op *huma.Operation) { op.MaxBodyBytes = maxBody })
	op.Errors = []int{
		http.StatusForbidden, http.StatusNotFound, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType,
		http.StatusUnprocessableEntity, http.StatusTooManyRequests, http.StatusServiceUnavailable,
	}
	huma.Register(api, op, s.listen)
}

type listenInput struct {
	RawBody []byte `contentType:"audio/wav"`
}

type listenOutput struct{ Body wire.VoiceListened }

// listen checks in this order: the screen, the rate, a free slot, the audio,
// that hearing is in-house, that it is set up, then the call. It answers the
// words only: neither the grammar nor the reader sees them here.
func (s *Service) listen(ctx context.Context, in *listenInput) (*listenOutput, error) {
	p := auth.From(ctx)
	if p.DeviceID == 0 || p.Kind == auth.KindService || p.Kind == auth.KindSSO {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Forbidden(sayNoScreen))
	}
	if wait, ok := s.take("listen", p.DeviceID, listenPerMinute); !ok {
		return nil, kit.Fail(ctx, s.deps.Log, kit.TryLaterAs(typeBusy, sayBusy, wait))
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		return nil, kit.Fail(ctx, s.deps.Log, kit.TryLaterAs(typeBusy, sayBusy, 3*time.Second))
	}
	if err := audible(in.RawBody); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	text, err := s.heard(ctx, in.RawBody)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &listenOutput{Body: wire.VoiceListened{Heard: text}}, nil
}

// audible refuses anything but a short, loud enough 16 kHz mono 16-bit PCM
// WAV with the plain 44-byte header.
func audible(b []byte) error {
	le := binary.LittleEndian
	if len(b) < headerLen || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" || string(b[12:16]) != "fmt " ||
		le.Uint32(b[16:20]) != 16 || le.Uint16(b[20:22]) != 1 || le.Uint16(b[22:24]) != 1 ||
		le.Uint32(b[24:28]) != sampleRate || le.Uint16(b[34:36]) != 16 || string(b[36:40]) != "data" ||
		int64(le.Uint32(b[40:44])) != int64(len(b)-headerLen) {
		return kit.BadMediaAs(typeAudio, sayBadAudio)
	}
	data := b[headerLen:]
	if len(data) > maxAudio {
		return kit.TooLargeAs(typeLong, sayTooLong)
	}
	if len(data) < minAudio || loudness(data) < quiet {
		return kit.InvalidAs(typeNothing, sayNothing)
	}
	return nil
}

// loudness is the root mean square of the samples.
func loudness(data []byte) float64 {
	n := len(data) / 2
	var sum float64
	for i := range n {
		v := float64(int16(binary.LittleEndian.Uint16(data[2*i:]))) //nolint:gosec // G115: a 16-bit sample read as signed, as it was written
		sum += v * v
	}
	return math.Sqrt(sum / float64(n))
}

// marks are what the service writes for a sound that is not a word:
// [BLANK_AUDIO], (wind blowing).
var marks = regexp.MustCompile(`\[[^\]]*\]|\([^)]*\)`)

// heard sends the recording and returns the words, cleaned. Only an in-house
// hearing service is ever sent one.
func (s *Service) heard(ctx context.Context, audio []byte) (string, error) {
	if integ, ok := kit.IntegrationOf(s.deps, Key); !ok || !integ.InHouse {
		return "", errors.New("voice: listen: the hear integration is not in-house")
	}
	conn, err := kit.Connect(ctx, s.deps, Key)
	if err != nil {
		if errors.Is(err, outside.ErrNotConfigured) {
			return "", kit.MissingAs(typeOff, sayHearingOff)
		}
		return "", fmt.Errorf("voice: listen: %w", err)
	}
	var form bytes.Buffer
	w := multipart.NewWriter(&form)
	part, err := w.CreateFormFile("file", "said.wav")
	if err != nil {
		return "", fmt.Errorf("voice: listen: %w", err)
	}
	if _, err := part.Write(audio); err != nil {
		return "", fmt.Errorf("voice: listen: %w", err)
	}
	if err := w.Close(); err != nil {
		return "", fmt.Errorf("voice: listen: %w", err)
	}
	callCtx, cancel := context.WithTimeout(ctx, hearFor)
	defer cancel()
	var out struct {
		Text string `json:"text"`
	}
	err = conn.JSON(callCtx, outside.Call{
		Method: http.MethodPost, URL: conn.Setting("address") + "/inference",
		Raw: form.Bytes(), ContentType: w.FormDataContentType(), Large: true, NoNote: true,
	}, &out)
	if err != nil {
		return "", s.refusal(ctx, err)
	}
	text := kit.PlainTextMax(spaced(marks.ReplaceAllString(out.Text, " ")), maxText)
	if text == "" {
		return "", kit.InvalidAs(typeNothing, sayNothing)
	}
	return text, nil
}

// refusal turns a failed call into the sentence a screen may show. Nothing
// the service said or its address is logged or sent.
func (s *Service) refusal(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return err
	}
	if errors.Is(err, outside.ErrRefused) || errors.Is(err, outside.ErrRevoked) || errors.Is(err, outside.ErrUnreachable) {
		why := "no answer"
		if status := outside.StatusOf(err); status != 0 {
			why = "status " + strconv.Itoa(status)
		}
		kit.Log(ctx, s.deps.Log).WarnContext(ctx, "voice: the hearing service did not hear", "why", why)
		return kit.Unavailable(typeDown, sayDown, err)
	}
	return fmt.Errorf("voice: listen: %w", err)
}
