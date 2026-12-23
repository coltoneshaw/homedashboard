package kit

import (
	"context"
	"errors"
	"fmt"
	"strings"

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
	default:
		return IntegrationConnected
	}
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
	secrets, _, err := resolvedSecrets(ctx, d, &integration)
	if err != nil {
		return nil, err
	}
	if env, fields := IntegrationMissing(d, &integration, secrets, settings); len(env)+len(fields) > 0 {
		return nil, fmt.Errorf("kit: connect %s: needs %s: %w", key, strings.Join(append(env, fields...), ", "),
			outside.ErrNotConfigured)
	}
	base := outside.NewConn(key, settings, secrets, d.Outside.Client())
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

// failureSentence says why reaching an outside system failed, for a parent.
// It is one of a few fixed sentences: the error itself may name an address
// or quote an answer, and stays in the log.
func failureSentence(err error) string {
	var refused home.Refused
	switch {
	case err == nil:
		return ""
	case errors.As(err, &refused):
		// The module said what is wrong in a sentence of its own.
		return refused.Msg
	case errors.Is(err, outside.ErrRevoked):
		return "It needs connecting again."
	case errors.Is(err, outside.ErrRefused):
		return "It answered and would not allow it. Check its token, and that it is switched on for this account."
	case errors.Is(err, outside.ErrUnreachable):
		return "It did not answer."
	default:
		return "The last attempt failed. The server's log says why."
	}
}
