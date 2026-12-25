// Package speech is Read to me: the server turns a sentence a screen shows
// into audio, because the wall's browser has no voices. The page decodes what
// POST /speech/say answers (Web Audio, so the policy needs no media source)
// and plays it through the wall's own speakers.
//
// The voice is self-hosted and free: Piper (https://github.com/OHF-Voice/piper1-gpl)
// in a container of its own, reached over HTTP like any outside system, so no
// sentence leaves the house. Piper is GPL; the app only talks to it over HTTP
// and is not covered by that license.
//
// What the module never does: it never writes the sentence, a hash of it or
// the audio to the database, the disk or a log; the request log does not
// carry a body, and the route is kit.Reads, so a good answer leaves no row at
// all. What it keeps is a small cache in memory (cache.go) that goes when the
// module is switched off.
//
// Quiet hours are the calendar's sounds setting (home.QuietHours). By design,
// when the calendar module is switched off the wall is not quiet, as for
// anything of a module that is off: a sound on request may play inside hours a
// parent set there. Admin says so beside the switch.
//
// What a sentence is cleaned of: control and format characters, and line
// breaks and tabs become one space. Markup (< and &) and Piper's raw-phoneme
// escape ([[ ... ]]) are not removed. Piper's HTTP server has no SSML and
// reads neither as a command (the escape only changes how words sound), and
// the sentence stays at most 160 characters under the same limits, so both
// are harmless there. An engine added later must be checked against this list,
// and one that reads SSML must escape or strip markup first.
//
// The module starts off (modules.Module.StartsOff): a household that sets the
// service up does not find the wall speaking by surprise.
package speech

import (
	"context"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// ID is the module's key and its topic.
const ID = "speech"

const (
	// Key names the integration in the environment, the database and the
	// log: INTEGRATION_SPEECH_ADDRESS is not a thing, the address is a
	// setting, and the service has no secret.
	Key = "speech"
	// DefaultAddress is where the optional compose service answers.
	DefaultAddress = "http://speech:5000"
	// DefaultVoice is the voice the compose service is started with.
	DefaultVoice = "en_US-kristin-medium"
	// StandInAddress is the address the field defaults to when the server was
	// started with MOCK_SPEECH_URL: the app reroutes it there.
	StandInAddress = "http://speech.stand-in"

	// pingEvery is how often the service is asked whether it answers, so
	// Admin and the screens know without anyone tapping.
	pingEvery = 5 * time.Minute
)

// StandIn is how the platform reroutes the speech service to its stand-in
// (internal/mock/speech). It has no secret.
var StandIn = home.StandIn{
	Key: Key, Name: "Speech", Made: "a voice", Variable: "MOCK_SPEECH_URL",
	Routes: []home.StandInRoute{{From: StandInAddress}},
}

// Service is the speech module.
type Service struct {
	deps home.Deps
	// engine is how the service is spoken to. Piper is the only one; a
	// second is a setting later.
	engine engine

	// cache holds recent audio, in memory of this copy only. Several copies
	// of the server each hold their own and that is correct: a miss costs one
	// synthesis, and nothing here is state the copies must agree on.
	cache *cache
	// limits is the per-screen rate and the number of syntheses at once,
	// also per copy: a guard against abuse, not a count, so it may differ a
	// little between copies.
	limits *limits
}

// New builds the service.
func New(deps home.Deps) *Service {
	// The clock is read when asked: a registry built with no dependencies,
	// as the list's own tests do, has none yet.
	now := func() time.Time { return deps.Clock.Now() }
	return &Service{deps: deps, engine: piper{}, cache: newCache(now), limits: newLimits(now)}
}

// Integrations is the speech service the module reads and asks.
func (s *Service) Integrations() []home.Integration {
	address := home.Field{
		Key: "address", Label: "Speech service address", Required: true, Address: true, Default: DefaultAddress,
		Help: "Where the speech service answers. The compose profile `speech` answers at " + DefaultAddress + ". Only you can set it: the server will call it.",
	}
	if s.deps.Outside.Rerouted(StandInAddress) {
		address.Default = StandInAddress
	}
	return []home.Integration{{
		Key:    Key,
		Name:   "Reading aloud",
		Detail: "Says a sentence aloud when someone taps Read. The voice runs in the house; nothing is sent out. It keeps the wall's quiet hours for sounds, set under Calendar; with Calendar switched off there are none.",
		Fields: []home.Field{
			address,
			{
				Key: "voice", Label: "Voice", Default: DefaultVoice,
				Help: "The voice the service was started with. It is only a name here: it tells the server when to forget what it said.",
			},
		},
		StandIn: &StandIn,
		InHouse: true,
		Check:   s.ping,
		Sync:    &home.Sync{Every: pingEvery, Run: s.pingSync},
	}}
}

// ping asks the service whether it is there, without making a sound.
func (s *Service) ping(ctx context.Context, conn *outside.Conn) error {
	return s.engine.health(ctx, conn)
}

// pingSync is the sync: it reads nothing, so the integration's state is fresh.
func (s *Service) pingSync(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
	return home.SyncReport{}, s.ping(ctx, conn)
}

// IntegrationChanged forgets what was said when a parent changes the
// service or the voice: the audio may be another voice now.
func (s *Service) IntegrationChanged(_ context.Context, key string) {
	if key == Key {
		s.forget()
	}
}

// Stop forgets what was said: nothing stays in memory while the module is off.
func (s *Service) Stop(context.Context) error {
	s.forget()
	return nil
}

func (s *Service) forget() { s.cache.clear() }

// the answer's headers are fixed here so a test can hold them.
const (
	contentType = "audio/wav"
	noStore     = "no-store"
)
