package voice_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/home"
	mockhear "github.com/coltoneshaw/homedashboard/internal/mock/hear"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/voice"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// ear is a house with Talk on and a hearing service behind it.
type ear struct {
	env   *apitest.Env
	admin *apitest.Client
	mock  *mockhear.Mock
	logs  *apitest.LogBuffer
}

// notInHouse is the voice service with its hearing declared as reaching
// outside the home: listen must refuse to run at all.
type notInHouse struct{ *voice.Service }

func (n notInHouse) Integrations() []home.Integration {
	list := n.Service.Integrations()
	for i := range list {
		list[i].InHouse = false
	}
	return list
}

type earOptions struct {
	noAddress  bool
	notInHouse bool
}

func listening(t *testing.T, o earOptions) ear {
	t.Helper()
	mock := mockhear.NewMock()
	service := httptest.NewServer(mock)
	t.Cleanup(service.Close)
	logs := &apitest.LogBuffer{}
	env := moduletest.New(t, apitest.WithLog(slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))),
		apitest.WithModules(func(deps home.Deps) []modules.Module {
			var talk any = voice.New(deps.For(voice.ID))
			if o.notInHouse {
				talk = notInHouse{talk.(*voice.Service)}
			}
			return []modules.Module{
				{ID: "meals", Name: "Meals", About: "m", Services: []any{stand{"grocery", "meals.grocery.added"}}},
				{ID: "me", Name: "People", About: "p", Core: true, Services: []any{stand{"todo", "tasks.added"}}},
				{ID: voice.ID, Name: "Talk", About: "t", StartsOff: true, Services: []any{talk}},
			}
		}))
	admin := env.AsParentWithPIN(t)
	apitest.WantStatus(t, apitest.Do(t, admin, http.MethodPut, "/api/v1/modules/voice", map[string]bool{"isEnabled": true}), http.StatusOK)
	if !o.noAddress {
		apitest.WantStatus(t, apitest.Do(t, admin, http.MethodPut, "/api/v1/integrations/"+voice.Key,
			wire.IntegrationInput{Settings: map[string]string{"address": service.URL}}), http.StatusOK)
	}
	return ear{env: env, admin: admin, mock: mock, logs: logs}
}

func listen(t *testing.T, env *apitest.Env, c *apitest.Client, wav []byte) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, env.URL+"/api/v1/voice/listen", bytes.NewReader(wav))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "audio/wav")
	c.Sign(req)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func problemType(t *testing.T, resp *http.Response) (string, string) {
	t.Helper()
	raw := new(bytes.Buffer)
	if _, err := raw.ReadFrom(resp.Body); err != nil {
		t.Fatal(err)
	}
	var body struct {
		Type string `json:"type"`
	}
	_ = json.Unmarshal(raw.Bytes(), &body)
	return body.Type, raw.String()
}

var spoken = mockhear.WAV(2*time.Second, 8000)

// The third kid lock exception, held to what the owner agreed (q654): a
// locked wall hears for the bare wall, a kid and a parent, and hearing writes
// nothing, tells nothing and logs nothing. Adding what was heard is 423.
func TestListeningPassesALockedWallAndChangesNothing(t *testing.T) {
	t.Parallel()
	h := listening(t, earOptions{})
	env := h.env
	wall := env.AsDevice(t)
	alex, wren := env.Person(t, "Alex"), env.Person(t, "Wren")
	apitest.WantStatus(t, apitest.Do(t, signedIn(t, env, wall, alex.ID), http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	events := env.Published(t)
	events()
	logged := func() int {
		t.Helper()
		return len(apitest.Decode[wire.LogList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/logs?level=debug,info,warn,error&limit=500", nil)).Entries)
	}
	before := logged()
	for _, row := range []struct {
		name string
		c    *apitest.Client
	}{{"the bare wall", wall}, {"a kid", signedIn(t, env, wall, wren.ID)}, {"a parent", signedIn(t, env, wall, alex.ID)}} {
		t.Run(row.name, func(t *testing.T) {
			resp := listen(t, env, row.c, spoken)
			apitest.WantStatus(t, resp, http.StatusOK)
			got := apitest.Decode[wire.VoiceHeard](t, resp)
			if got.Heard != mockhear.Sentence || len(got.Items) == 0 {
				t.Errorf("heard: %+v", got)
			}
		})
	}
	if got := events(); len(got) != 0 {
		t.Errorf("listening told %v", got)
	}
	if after := logged(); after != before {
		t.Errorf("the logs went from %d to %d entries", before, after)
	}
	for _, c := range []*apitest.Client{wall, signedIn(t, env, wall, wren.ID)} {
		apitest.WantStatus(t, confirm(t, c, wire.VoiceSaid{Kind: "grocery", Fields: map[string]string{"name": "milk"}}), http.StatusLocked)
	}
}

func TestListeningAnswersEachRefusalWithItsType(t *testing.T) {
	t.Parallel()
	badHeader := append([]byte{}, spoken...)
	copy(badHeader[22:24], []byte{2, 0}) // two channels
	long := mockhear.WAV(15200*time.Millisecond, 8000)
	huge := mockhear.WAV(30*time.Second, 8000)
	for _, row := range []struct {
		name     string
		opts     earOptions
		as       func(h ear) *apitest.Client
		before   func(h ear)
		wav      []byte
		status   int
		wantType string
	}{
		{name: "a token is not a screen", as: func(h ear) *apitest.Client { return h.env.AsService(t, "write") }, wav: spoken, status: http.StatusForbidden},
		{name: "no address set", opts: earOptions{noAddress: true}, wav: spoken, status: http.StatusNotFound, wantType: "voice_hearing_off"},
		{name: "over fifteen seconds", wav: long, status: http.StatusRequestEntityTooLarge, wantType: "voice_too_long"},
		{name: "two channels", wav: badHeader, status: http.StatusUnsupportedMediaType, wantType: "voice_bad_audio"},
		{name: "not a wav", wav: []byte(strings.Repeat("x", 2000)), status: http.StatusUnsupportedMediaType, wantType: "voice_bad_audio"},
		{name: "too short", wav: mockhear.WAV(100*time.Millisecond, 8000), status: http.StatusUnprocessableEntity, wantType: "voice_nothing_heard"},
		{name: "silent", wav: mockhear.WAV(2*time.Second, 0), status: http.StatusUnprocessableEntity, wantType: "voice_nothing_heard"},
		{name: "only marks came back", before: func(h ear) { h.mock.SetSaying("[music] (laughs)") }, wav: spoken, status: http.StatusUnprocessableEntity, wantType: "voice_nothing_heard"},
		{name: "the service is down", before: func(h ear) { h.mock.SetDown(true) }, wav: spoken, status: http.StatusServiceUnavailable, wantType: "voice_hearing_down"},
		// Past the body limit the server refuses before Talk reads it: 413, untyped.
		{name: "far over the limit", wav: huge, status: http.StatusRequestEntityTooLarge},
		// Order: the audio is judged before the service is asked.
		{name: "bad audio with hearing off", opts: earOptions{noAddress: true}, wav: badHeader, status: http.StatusUnsupportedMediaType, wantType: "voice_bad_audio"},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			h := listening(t, row.opts)
			c := h.env.AsDevice(t)
			if row.as != nil {
				c = row.as(h)
			}
			if row.before != nil {
				row.before(h)
			}
			resp := listen(t, h.env, c, row.wav)
			apitest.WantStatus(t, resp, row.status)
			if got, body := problemType(t, resp); row.wantType != "" && got != row.wantType {
				t.Errorf("type %q, want %q: %s", got, row.wantType, body)
			}
		})
	}
}

// Six a minute for a screen, shared with typed sentences; the rate is
// checked before the audio, so bad audio past it is 429 too.
func TestListeningIsLimitedWithTypedSentences(t *testing.T) {
	t.Parallel()
	h := listening(t, earOptions{})
	wall := h.env.AsDevice(t)
	for range 3 {
		apitest.WantStatus(t, hear(t, wall, said), http.StatusOK)
		apitest.WantStatus(t, listen(t, h.env, wall, spoken), http.StatusOK)
	}
	for _, wav := range [][]byte{spoken, []byte("nope")} {
		resp := listen(t, h.env, wall, wav)
		apitest.WantStatus(t, resp, http.StatusTooManyRequests)
		if resp.Header.Get("Retry-After") == "" {
			t.Error("no Retry-After")
		}
		if got, body := problemType(t, resp); got != "voice_busy" {
			t.Errorf("type %q: %s", got, body)
		}
	}
	apitest.WantStatus(t, hear(t, wall, said), http.StatusTooManyRequests)
}

// What the service says when it refuses, and what it heard, never reach the
// answer's error or the log.
func TestListeningNeverPassesOnWhatTheServiceSaid(t *testing.T) {
	t.Parallel()
	const marker = "MARKER-7f3a-from-the-service"
	h := listening(t, earOptions{})
	h.mock.SetRefusal(marker)
	resp := listen(t, h.env, h.env.AsDevice(t), spoken)
	apitest.WantStatus(t, resp, http.StatusServiceUnavailable)
	if _, body := problemType(t, resp); strings.Contains(body, marker) {
		t.Errorf("the answer carries the service's body: %s", body)
	}
	h.mock.SetRefusal("")
	const secret = "add the hidden birthday present to the grocery list"
	h.mock.SetSaying(secret)
	apitest.WantStatus(t, listen(t, h.env, h.env.AsDevice(t), spoken), http.StatusOK)
	for _, word := range []string{marker, "birthday present"} {
		if strings.Contains(h.logs.String(), word) {
			t.Errorf("the log carries %q", word)
		}
	}
}

// Hearing declared as reaching outside the home is refused before any
// recording leaves the server: the owner's terms hold only in house.
func TestListeningRefusesHearingThatIsNotInHouse(t *testing.T) {
	t.Parallel()
	h := listening(t, earOptions{notInHouse: true})
	resp := listen(t, h.env, h.env.AsDevice(t), spoken)
	apitest.WantStatus(t, resp, http.StatusInternalServerError)
	if got := h.mock.Calls(); got != 0 {
		t.Errorf("the service was called %d times", got)
	}
}
