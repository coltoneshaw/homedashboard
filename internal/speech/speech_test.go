package speech_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	mockspeech "github.com/coltoneshaw/homedashboard/internal/mock/speech"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	say  = "/api/v1/speech/say"
	said = "The soccer game is at four o'clock."
)

// syncedBuffer is a log a test can read while the server writes to it.
type syncedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncedBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncedBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// house is one test's world: the whole server, the speech service's
// stand-in behind it, a parent who has switched reading aloud on and set its
// address.
type house struct {
	env  *apitest.Env
	mock *mockspeech.Mock
	// address is where the stand-in answers.
	address string
	logs    *syncedBuffer
	// parent reads, as a parent signed in on a screen; admin changes settings
	// with a parent's PIN behind it, which a read does not take.
	parent, admin *apitest.Client
}

func newHouse(t *testing.T, opts ...apitest.Option) house {
	t.Helper()
	mock := mockspeech.NewMock()
	service := httptest.NewServer(mock)
	t.Cleanup(service.Close)
	logs := &syncedBuffer{}
	env := moduletest.New(t, append(opts, apitest.WithLog(slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))))...)
	h := house{env: env, mock: mock, address: service.URL, logs: logs, admin: env.AsParentWithPIN(t)}
	// Made after the PIN is set: setting it ends the person's sessions.
	h.parent = env.AsParent(t)
	// A parent's settings for a module that is off are not there to change.
	h.switchOn(t, true)
	apitest.WantStatus(t, apitest.Do(t, h.admin, http.MethodPut, "/api/v1/integrations/speech",
		wire.IntegrationInput{Settings: map[string]string{"address": service.URL}}), http.StatusOK)
	return h
}

func (h house) switchOn(t *testing.T, on bool) {
	t.Helper()
	apitest.WantStatus(t, apitest.Do(t, h.admin, http.MethodPut, "/api/v1/modules/speech", map[string]bool{"isEnabled": on}), http.StatusOK)
}

func sayText(t *testing.T, c *apitest.Client, text string) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, say, wire.SpeechSay{Text: text})
}

// problem is the type of a refusal.
func problem(t *testing.T, resp *http.Response) string {
	t.Helper()
	var body struct {
		Type string `json:"type"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body.Type
}

func TestReadingAloudStartsOffAndAnswersAudioOnceSwitchedOn(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	wall := h.env.AsDevice(t)

	// A real household starts with it off (the module says StartsOff, held in
	// the modules tests): the route is not there, and the list says so.
	h.switchOn(t, false)
	apitest.WantStatus(t, sayText(t, wall, said), http.StatusNotFound)
	for _, m := range apitest.Decode[wire.ModuleList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/modules", nil)).Modules {
		if m.ID == "speech" && m.IsEnabled {
			t.Fatal("reading aloud is on after a parent switched it off")
		}
	}

	h.switchOn(t, true)
	kid := h.env.AsPerson(t, h.env.Person(t, "Wren").ID)
	for name, c := range map[string]*apitest.Client{"the bare wall": wall, "a kid": kid, "a parent": h.parent} {
		t.Run(name, func(t *testing.T) {
			resp := sayText(t, c, said)
			apitest.WantStatus(t, resp, http.StatusOK)
			if got := resp.Header.Get("Content-Type"); got != "audio/wav" {
				t.Errorf("Content-Type %q", got)
			}
			if got := resp.Header.Get("Cache-Control"); got != "no-store" {
				t.Errorf("Cache-Control %q", got)
			}
			body, err := io.ReadAll(resp.Body)
			if err != nil || !bytes.Equal(body, mockspeech.WAV()) {
				t.Errorf("the audio is not the service's: %d bytes, %v", len(body), err)
			}
		})
	}

	h.switchOn(t, false)
	apitest.WantStatus(t, sayText(t, wall, said), http.StatusNotFound)
}

// TestAStreamingEnginesFileIsAnsweredWithRightLengths holds what the page's
// decoder needs: whatever length the engine's header claims, the answer is a
// complete file whose lengths are its own.
func TestAStreamingEnginesFileIsAnsweredWithRightLengths(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.mock.SetStreamed(true)
	resp := sayText(t, h.env.AsDevice(t), said)
	apitest.WantStatus(t, resp, http.StatusOK)
	body, err := io.ReadAll(resp.Body)
	if err != nil || !bytes.Equal(body, mockspeech.WAV()) {
		t.Fatalf("the answer is not the plain file: %d bytes, %v", len(body), err)
	}
	if got := binary.LittleEndian.Uint32(body[4:]); int(got) != len(body)-8 {
		t.Errorf("RIFF length %d in a file of %d", got, len(body))
	}
	if got := binary.LittleEndian.Uint32(body[40:]); int(got) != len(body)-44 {
		t.Errorf("data length %d in a file of %d", got, len(body))
	}
}

func TestWhoMayAskAndWhatIsAsked(t *testing.T) {
	t.Parallel()
	h := newHouse(t, apitest.WithHousehold())
	wall := h.env.AsDevice(t)

	for _, tc := range []struct {
		name   string
		client *apitest.Client
		text   string
		status int
	}{
		{"nobody signed in", h.env.Anonymous(), said, http.StatusUnauthorized},
		{"a read token", h.env.AsService(t, auth.ScopeRead), said, http.StatusForbidden},
		{"a write token", h.env.AsService(t, auth.ScopeWrite), said, http.StatusForbidden},
		{"an admin token", h.env.AsService(t, auth.ScopeAdmin), said, http.StatusForbidden},
		{"the household's sign-in on no screen", h.env.AsHouseholdKid(t), said, http.StatusForbidden},
		{"nothing but spaces and control characters", wall, " \t\n\x07 ", http.StatusUnprocessableEntity},
		{"nothing", wall, "", http.StatusUnprocessableEntity},
		{"too long", wall, strings.Repeat("a", 161), http.StatusUnprocessableEntity},
		{"the longest", wall, strings.Repeat("é", 160), http.StatusOK},
		{"a sentence with a line break", wall, "One line.\nAnother.", http.StatusOK},
		{"markup and a phoneme mark pass through", wall, "<b>Hi</b> & [[ h aɪ ]] there", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apitest.WantStatus(t, sayText(t, tc.client, tc.text), tc.status)
		})
	}
	if got := h.mock.Spoken(); got != 3 {
		t.Errorf("the service made %d sentences, want only the three that were asked properly", got)
	}
}

// TestTheServiceNotAnsweringIsASentenceAndNothingElse also holds that nothing
// on the request path writes. The route is kit.Reads, so the store refuses
// every write for the request (store.ReadOnly): a call through kit.Connect
// that succeeds is a 200, and one that fails is a 503 speech_down and no
// notice, never a 500 from a refused write (a state row, a log row, a notice).
func TestTheServiceNotAnsweringIsASentenceAndNothingElse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		fail func(*mockspeech.Mock)
	}{
		{"it is down", func(m *mockspeech.Mock) { m.SetDown(true) }},
		{"it answers something that is not audio", func(m *mockspeech.Mock) { m.SetGarbage(true) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := newHouse(t)
			wall := h.env.AsDevice(t)
			apitest.WantStatus(t, sayText(t, wall, "A sentence that works."), http.StatusOK)
			tc.fail(h.mock)
			resp := sayText(t, wall, said)
			apitest.WantStatus(t, resp, http.StatusServiceUnavailable)
			var body struct {
				Type   string `json:"type"`
				Detail string `json:"detail"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Type != "speech_down" || body.Detail != "Reading aloud is not working right now." {
				t.Errorf("answer: %+v", body)
			}
			for _, n := range apitest.Decode[wire.NoticeList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/notices", nil)).Notices {
				if n.Module == "speech" {
					t.Errorf("a notice: %+v", n)
				}
			}
		})
	}
}

func TestQuietHoursRefuseASound(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	wall := h.env.AsDevice(t)

	apitest.WantStatus(t, apitest.Do(t, h.parent, http.MethodPut, "/api/v1/calendar/sounds", wire.SoundsInput{
		QuietHours: wire.SoundsQuietHours{Enabled: true, Start: "21:00", End: "07:00"}, Calendars: []wire.SoundsFeedInput{},
	}), http.StatusOK)
	settings, err := h.env.DB.SettingsGet(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	local := h.env.Clock.Now().In(settings.Location())
	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, settings.Location())
	for _, tc := range []struct {
		at     time.Duration
		status int
	}{{12 * time.Hour, http.StatusOK}, {22 * time.Hour, http.StatusConflict}, {24*time.Hour + 3*time.Hour, http.StatusConflict}, {24*time.Hour + 8*time.Hour, http.StatusOK}} {
		h.env.Clock.Advance(midnight.Add(tc.at).Sub(h.env.Clock.Now()))
		// A new sentence each time: a cached one is not a sound made now,
		// but quiet time is asked first all the same.
		resp := sayText(t, wall, said+" "+tc.at.String())
		apitest.WantStatus(t, resp, tc.status)
		if tc.status == http.StatusConflict {
			if got := problem(t, resp); got != "speech_quiet" {
				t.Errorf("quiet time answered type %q", got)
			}
		}
	}
	// Said before quiet time, still refused in it.
	h.env.Clock.Advance(midnight.Add(48*time.Hour + 22*time.Hour).Sub(h.env.Clock.Now()))
	apitest.WantStatus(t, sayText(t, wall, said+" "+(12*time.Hour).String()), http.StatusConflict)
}

func TestTooManyAsksAreRefusedAndACachedSentenceCostsNothing(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	wall, other := h.env.AsDevice(t), h.env.AsDevice(t)

	for i := range 6 {
		apitest.WantStatus(t, sayText(t, wall, "Sentence "+strconv.Itoa(i)), http.StatusOK)
	}
	resp := sayText(t, wall, "Sentence 6")
	apitest.WantStatus(t, resp, http.StatusTooManyRequests)
	if retry, err := strconv.Atoi(resp.Header.Get("Retry-After")); err != nil || retry < 1 || retry > 60 {
		t.Errorf("Retry-After %q", resp.Header.Get("Retry-After"))
	}
	if got := problem(t, resp); got != "speech_busy" {
		t.Errorf("type %q", got)
	}
	// What was said before is kept and costs no ask; another screen has its own.
	apitest.WantStatus(t, sayText(t, wall, "Sentence 3"), http.StatusOK)
	apitest.WantStatus(t, sayText(t, other, "Sentence 6"), http.StatusOK)
	if got := h.mock.Spoken(); got != 7 {
		t.Errorf("the service made %d sentences, want 7", got)
	}
	// A minute later the screen may ask again.
	h.env.Clock.Advance(time.Minute)
	apitest.WantStatus(t, sayText(t, wall, "Sentence 7"), http.StatusOK)
}

func TestWhatWasSaidIsKeptInMemoryAndForgottenWhenTheVoiceChangesOrTheModuleStops(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	wall := h.env.AsDevice(t)

	for range 3 {
		apitest.WantStatus(t, sayText(t, wall, said), http.StatusOK)
	}
	if got := h.mock.Spoken(); got != 1 {
		t.Fatalf("three asks made %d sentences", got)
	}
	// A day later it is made again.
	h.env.Clock.Advance(25 * time.Hour)
	apitest.WantStatus(t, sayText(t, wall, said), http.StatusOK)
	if got := h.mock.Spoken(); got != 2 {
		t.Fatalf("after a day: %d", got)
	}
	// Another voice is another sentence.
	apitest.WantStatus(t, apitest.Do(t, h.admin, http.MethodPut, "/api/v1/integrations/speech",
		wire.IntegrationInput{Settings: map[string]string{"address": h.address, "voice": "en_US-amy-medium"}}), http.StatusOK)
	apitest.WantStatus(t, sayText(t, wall, said), http.StatusOK)
	if got := h.mock.Spoken(); got != 3 {
		t.Fatalf("after another voice: %d", got)
	}
	// Off and on again forgets it.
	h.switchOn(t, false)
	h.switchOn(t, true)
	apitest.WantStatus(t, sayText(t, wall, said), http.StatusOK)
	if got := h.mock.Spoken(); got != 4 {
		t.Fatalf("after the module was off: %d", got)
	}
}

// TestTheStateTheScreensReadFollowsTheService holds what the page draws the
// Read control by: the integration is connected while the service answers, and
// the sync (a job the platform makes) tells when it stops.
func TestTheStateTheScreensReadFollowsTheService(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	state := func() string {
		t.Helper()
		for _, i := range apitest.Decode[wire.IntegrationList](t, apitest.Do(t, h.env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)).Integrations {
			if i.Key == "speech" {
				return i.State
			}
		}
		t.Fatal("not among the integrations")
		return ""
	}
	if got := state(); got != "connected" {
		t.Fatalf("with the service up: %q", got)
	}
	h.mock.SetDown(true)
	ran := false
	for range 2 {
		// The job runs the sync when it is due, which the clock decides.
		h.env.Clock.Advance(10 * time.Minute)
		for _, job := range h.env.Modules.Jobs() {
			if job.Name == "speech.sync" {
				ran = true
				_ = job.Run(t.Context())
			}
		}
	}
	if !ran {
		t.Fatal("no job pings the service")
	}
	if got := state(); got != "failing" {
		t.Fatalf("with the service down: %q", got)
	}
}
