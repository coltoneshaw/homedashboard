// Package push sends notices to the family's phones by web push. A person
// turns them on for themselves on their own phone, and a parent can see and
// remove what is on.
//
// A subscription's address is a capability: whoever has it can reach that
// phone. It is kept sealed and is never in a response, a log, an error or a
// notice.
package push

import (
	"context"
	"net/url"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/webpush"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// Topic is the event topic of who gets notices on which phone.
const Topic = "push"

// logKind is the kind of entry turning notices on or off makes in a person's
// log.
const logKind = "phone"

// What the server lacks, as Admin says it.
const (
	noKey       = "INTEGRATION_WEBPUSH_VAPID_KEY is not set on the server."
	noSealKey   = "INTEGRATIONS_SEAL_KEY is not set on the server."
	noPublicURL = "PUBLIC_URL is not an https address."
)

// Service is notices on phones.
type Service struct {
	deps   home.Deps
	writes *limiter
}

// New builds the service.
func New(deps home.Deps) *Service {
	return &Service{deps: deps, writes: newLimiter(func() time.Time { return deps.Clock.Now() })}
}

// Integrations declares the push services as one outside system.
func (s *Service) Integrations() []home.Integration {
	return []home.Integration{*integration()}
}

func integration() *home.Integration {
	return &home.Integration{
		Key:    webpush.IntegrationKey,
		Name:   "Notices on phones",
		Detail: "Sends a phone a short fixed line through its browser's push service (Apple, Google or Mozilla). The line never says who or what.",
		Secrets: []home.Secret{{
			Name: webpush.SecretVAPIDKey, Label: "Key", EnvOnly: true,
			Help: "Make one with: homedashboard push-key.",
		}},
		Fields: []home.Field{{
			Key: "subject", Label: "Contact for the push services",
			Help:  "A mailto: or https: address they can reach you at. Empty uses this app's own address.",
			Valid: validSubject,
		}},
		PublicOnly: true,
	}
}

// validSubject takes what the push services take: a mailto: or https:
// address.
func validSubject(_ context.Context, _ *outside.Conn, value string) error {
	u, err := url.Parse(value)
	if err == nil && (u.Scheme == "mailto" && strings.Contains(u.Opaque, "@") || u.Scheme == "https" && u.Host != "") {
		return nil
	}
	return kit.Refuse("The contact must start with mailto: or https:.")
}

// setup is whether the server can send, and with which key.
type setup struct {
	key webpush.Key
	// hasKey is true when key is usable, whatever else is missing.
	hasKey  bool
	missing []string
}

func (u *setup) enabled() bool { return len(u.missing) == 0 }

func (s *Service) setup() setup {
	var u setup
	secrets, _ := kit.ResolvedSecrets(s.deps, integration(), nil)
	if value, ok := secrets.Get(webpush.IntegrationKey, webpush.SecretVAPIDKey); ok {
		if key, err := webpush.ParseKey(value.Reveal()); err == nil {
			u.key, u.hasKey = key, true
		}
	}
	if !u.hasKey {
		u.missing = append(u.missing, noKey)
	}
	if !s.deps.Outside.CanSeal() {
		u.missing = append(u.missing, noSealKey)
	}
	if at, err := url.Parse(s.deps.PublicURL); err != nil || at.Scheme != "https" || at.Host == "" {
		u.missing = append(u.missing, noPublicURL)
	}
	return u
}

// Ended says in the person's log that a change to a device ended their
// notices on it. The device's own routes call it: the store removes the
// subscription in the same transaction as the change.
func Ended(ctx context.Context, d *store.Device) {
	logOff(ctx, d.NoticesEndedFor, d.Name)
}

func logOff(ctx context.Context, personID int64, device string) {
	kit.Logs(ctx, kit.LogLine{PersonID: personID, Kind: logKind, Title: "Notices turned off on " + device, Private: true})
}

// Jobs is the sending and the sweep.
func (s *Service) Jobs() []worker.Job {
	return []worker.Job{
		{Name: "push.send", Every: sendEvery, Run: s.send},
		{Name: "push.sweep", Every: sweepEvery, Run: s.sweep},
	}
}

const (
	sweepEvery = 10 * time.Minute
	// oldKeyLife is how long a subscription made with a key the server no
	// longer has is kept, for its person to turn on again.
	oldKeyLife = 30 * 24 * time.Hour
)
