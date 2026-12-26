package kit

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// What an outside system is, as Admin shows it.
const (
	// IntegrationPlanned is one the plan names and no module has built.
	IntegrationPlanned = "planned"
	// IntegrationNeedsSetup is missing a secret or a required field.
	IntegrationNeedsSetup = "needs_setup"
	// IntegrationNeedsConnecting is set up, and no parent has given it
	// their permission yet.
	IntegrationNeedsConnecting = "needs_connecting"
	// IntegrationReady has everything it needs and has not been tried.
	IntegrationReady = "ready"
	// IntegrationConnected answered the last time it was tried.
	IntegrationConnected = "connected"
	// IntegrationFailing did not.
	IntegrationFailing = "failing"
	// IntegrationNeedsChoice answered, and waits for a parent to choose
	// something (which budget) before it can be read.
	IntegrationNeedsChoice = "needs_choice"
)

const (
	// integrationsTopic is what an open Admin refetches when one changes.
	integrationsTopic = "integrations"
	// integrationNotice is raised while an integration is failing, with the
	// integration's key as its subject.
	integrationNotice = "admin.integration"
)

// IntegrationOf returns the outside system a module declared under a key.
func IntegrationOf(d home.Deps, key string) (home.Integration, bool) {
	if d.Src == nil {
		return home.Integration{}, false
	}
	for i := range d.Src.Integrations {
		if d.Src.Integrations[i].Key == key {
			return d.Src.Integrations[i], true
		}
	}
	return home.Integration{}, false
}

// IntegrationSettings is what a parent set for an integration's fields over
// their defaults, and nothing it did not declare.
func IntegrationSettings(i *home.Integration, kept map[string]string) map[string]string {
	out := make(map[string]string, len(i.Fields))
	for _, field := range i.Fields {
		out[field.Key] = field.Default
		if value := strings.TrimSpace(kept[field.Key]); value != "" {
			out[field.Key] = value
		}
	}
	return out
}

// IntegrationMissing is what an integration still needs before it can be
// tried: the environment variables of the secrets that were neither given
// nor typed (secrets is ResolvedSecrets' answer), then the labels of the
// required fields a parent has not filled in.
func IntegrationMissing(
	d home.Deps, i *home.Integration, secrets outside.Secrets, settings map[string]string,
) (env, fields []string) {
	env = secrets.Missing(i.Key, i.SecretNames())
	if i.OAuth != nil && !d.Outside.CanSeal() {
		// A permission cannot be kept without the key it is sealed with.
		env = append(env, outside.SealKeyEnv)
	}
	for _, field := range i.Fields {
		if field.Required && settings[field.Key] == "" {
			fields = append(fields, field.Label)
		}
	}
	return env, fields
}

// IntegrationState is where an integration stands, as Admin names it.
// secrets is ResolvedSecrets' answer.
func IntegrationState(
	d home.Deps, i *home.Integration, secrets outside.Secrets, kept *store.Integration, accounts int,
) string {
	env, fields := IntegrationMissing(d, i, secrets, IntegrationSettings(i, kept.Settings))
	switch {
	case len(env)+len(fields) > 0:
		return IntegrationNeedsSetup
	case i.OAuth != nil && accounts == 0:
		return IntegrationNeedsConnecting
	case kept.CheckedAt == nil:
		return IntegrationReady
	case kept.Failure != "":
		return IntegrationFailing
	case kept.NeedsField != "":
		return IntegrationNeedsChoice
	default:
		return IntegrationConnected
	}
}

// IntegrationStates is where every integration of a module that is on stands,
// by key, as the state name alone (IntegrationConnected and the others): never
// the failure, an address or a field, so a reader who is not a parent may be
// given it. A module that is switched off is left out of the map, and so
// reads as not connected. It is one read for all of them, not one per
// integration.
func IntegrationStates(ctx context.Context, d home.Deps) (map[string]string, error) {
	// Nobody to ask which modules are on means none is: it fails closed.
	if d.Src == nil || len(d.Src.Integrations) == 0 || d.Src.ModuleOn == nil {
		return map[string]string{}, nil
	}
	declared := d.Src.Integrations
	out := make(map[string]string, len(declared))
	kept, err := d.DB.Integrations(ctx)
	if err != nil {
		return nil, fmt.Errorf("kit: integration states: %w", err)
	}
	accounts, err := d.DB.IntegrationAccounts(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("kit: integration states: %w", err)
	}
	typed, err := d.DB.IntegrationSecrets(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("kit: integration states: %w", err)
	}
	for n := range declared {
		i := &declared[n]
		on, err := d.Src.ModuleOn(ctx, i.Module)
		if err != nil {
			return nil, fmt.Errorf("kit: integration states: %w", err)
		}
		if !on {
			continue
		}
		row, ok := kept[i.Key]
		if !ok {
			row = store.Integration{Key: i.Key}
		}
		secrets, _ := ResolvedSecrets(d, i, typed)
		count := 0
		for a := range accounts {
			if accounts[a].Key == i.Key {
				count++
			}
		}
		out[i.Key] = IntegrationState(d, i, secrets, &row, count)
	}
	return out, nil
}

// Connect returns an outside system ready to call: what a parent set for it,
// its secrets, and the HTTP client. The error is outside.ErrNotConfigured,
// naming what is missing, when it is not set up; a handler that needs it
// answers with kit.When(err, outside.ErrNotConfigured, "...").
//
//	conn, err := kit.Connect(ctx, s.deps, "home_assistant")
//	err = conn.JSON(ctx, outside.Call{URL: conn.Setting("url") + "/api/states", Bearer: conn.Secret("TOKEN")}, &states)
//
// For a system each parent authorizes it is the connection of the first of
// them; ConnectAs is one person's.
func Connect(ctx context.Context, d home.Deps, key string) (*outside.Conn, error) {
	conns, err := connections(ctx, d, key)
	if err != nil {
		return nil, err
	}
	return conns[0], nil
}

// ConnectAs returns an outside system as one person who authorized it.
// outside.ErrNotConfigured when they have not.
func ConnectAs(ctx context.Context, d home.Deps, key string, personID int64) (*outside.Conn, error) {
	conns, err := connections(ctx, d, key)
	if err != nil {
		return nil, err
	}
	for _, conn := range conns {
		if conn.PersonID == personID {
			return conn, nil
		}
	}
	return nil, fmt.Errorf("kit: connect %s: person %d has not connected: %w", key, personID, outside.ErrNotConfigured)
}

// Choices asks an outside system what one of its choice fields can be set
// to. store.ErrNotFound for a field that is not a choice;
// outside.ErrNotConfigured until the system can be reached.
func Choices(ctx context.Context, d home.Deps, key, field string) ([]home.Choice, error) {
	integration, ok := IntegrationOf(d, key)
	if !ok {
		return nil, fmt.Errorf("kit: choices of %s: %w", key, store.ErrNotFound)
	}
	for i := range integration.Fields {
		if integration.Fields[i].Key != field || integration.Fields[i].Choices == nil {
			continue
		}
		conn, err := Connect(ctx, d, key)
		if err != nil {
			return nil, err
		}
		choices, err := integration.Fields[i].Choices(ctx, conn)
		if err != nil {
			return nil, fmt.Errorf("kit: choices of %s.%s: %w", key, field, err)
		}
		return choices, nil
	}
	return nil, fmt.Errorf("kit: choices of %s.%s: %w", key, field, store.ErrNotFound)
}

// connections is every way an outside system can be called now: one for a
// system the household reaches with a token, one per person for a system
// they each authorize. Never empty without an error.
func connections(ctx context.Context, d home.Deps, key string) ([]*outside.Conn, error) {
	integration, ok := IntegrationOf(d, key)
	if !ok {
		return nil, fmt.Errorf("kit: connect %s: no module declares it: %w", key, outside.ErrNotConfigured)
	}
	kept, err := d.DB.Integration(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("kit: connect %s: %w", key, err)
	}
	settings := IntegrationSettings(&integration, kept.Settings)
	secrets, err := resolvedSecrets(ctx, d, &integration)
	if err != nil {
		return nil, err
	}
	if env, fields := IntegrationMissing(d, &integration, secrets, settings); len(env)+len(fields) > 0 {
		return nil, fmt.Errorf("kit: connect %s: needs %s: %w", key, strings.Join(append(env, fields...), ", "),
			outside.ErrNotConfigured)
	}
	client := d.Outside.Client()
	if integration.InHouse {
		client = client.InHouse()
	}
	if integration.PublicOnly {
		client = client.PublicOnly()
	}
	base := outside.NewConn(key, settings, secrets, client)
	if integration.OAuth == nil {
		return []*outside.Conn{base}, nil
	}
	accounts, err := d.DB.IntegrationAccounts(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("kit: connect %s: %w", key, err)
	}
	if len(accounts) == 0 {
		return nil, fmt.Errorf("kit: connect %s: nobody has connected: %w", key, outside.ErrNotConfigured)
	}
	conns := make([]*outside.Conn, 0, len(accounts))
	for i := range accounts {
		conns = append(conns, base.As(accounts[i].ID, accounts[i].PersonID, accessFor(d, &integration, base, accounts[i].ID)))
	}
	return conns, nil
}

// changedWithin is how long a module's watcher has to hear of a change: a
// slow module does not hold the parent's save.
const changedWithin = 2 * time.Second

// Changed tells the module that declares an integration that a parent changed
// it: a setting, a key, a connection made or taken away. Call it after the
// change is kept, never inside its transaction, so a rollback cannot leave a
// module told of a change that did not happen. Only the services of the
// declaring module that implement home.IntegrationWatcher are called, whether
// or not the module is switched on, each with the request's context and its
// own short deadline, and with the key and nothing else. A watcher that
// panics, or that is too slow, is logged and ignored.
//
// A watcher must not block, and must return when its context is done: it is
// called in line, so one that ignores the context holds the request as long
// as it likes. It is told only of what a parent changed. The sync's own work
// (a refreshed token, a status that flipped after a check) is not a change
// and never calls it.
//
// It is told on every copy of the server: the change is also published on the
// bus as IntegrationWatched with the key, and each other copy calls its own
// watchers when it hears it (RemoteWatchers).
func Changed(ctx context.Context, d home.Deps, key string) {
	if callWatchers(ctx, d, key) && d.Bus != nil {
		d.Bus.Publish(ctx, events.Event{Type: IntegrationWatched, Subject: key})
	}
}

// IntegrationWatched is the bus event that tells the other copies of the
// server that a parent changed an integration; its Subject is the key.
const IntegrationWatched = "integration.watched"

// callWatchers calls the watchers of the module that declares key and says
// whether the integration belongs to a module.
func callWatchers(ctx context.Context, d home.Deps, key string) bool {
	integration, ok := IntegrationOf(d, key)
	if !ok || integration.Module == "" {
		return false
	}
	for i := range d.Src.Watchers {
		w := d.Src.Watchers[i]
		if w.Module == integration.Module {
			tell(ctx, d, w, key)
		}
	}
	return true
}

// RemoteWatchers is the sink that tells this copy's watchers of a change a
// parent made through another copy. It acts only on what another copy
// published: this copy's own change was told in line by Changed.
func RemoteWatchers(d home.Deps) events.Sink { return remoteWatchers{d} }

type remoteWatchers struct{ d home.Deps }

// Handle calls the watchers for a remote IntegrationWatched.
func (r remoteWatchers) Handle(ctx context.Context, e events.Event) error {
	if e.Remote && e.Type == IntegrationWatched && e.Subject != "" {
		callWatchers(ctx, r.d, e.Subject)
	}
	return nil
}

func tell(ctx context.Context, d home.Deps, w home.ModuleWatcher, key string) {
	defer func() {
		if recover() != nil {
			Log(ctx, d.Log).ErrorContext(ctx, "an integration watcher failed unexpectedly", "module", w.Module, "integration", key)
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, changedWithin)
	defer cancel()
	w.Watcher.IntegrationChanged(ctx, key)
}
