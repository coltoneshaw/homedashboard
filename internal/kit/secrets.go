package kit

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Where a secret an integration needs comes from, as Admin shows it.
const (
	// SecretFromEnvironment is INTEGRATION_<KEY>_<NAME>. It wins.
	SecretFromEnvironment = "environment"
	// SecretTyped is what a parent typed in Admin, kept sealed.
	SecretTyped = "typed"
	// SecretNone is neither.
	SecretNone = "none"
)

// Why a parent cannot type a secret in Admin.
const (
	// CannotTypeEnvironment means the environment holds it, and wins.
	CannotTypeEnvironment = "environment"
	// CannotTypeNoSealKey means the server has no INTEGRATIONS_SEAL_KEY, so
	// nothing typed can be kept.
	CannotTypeNoSealKey = "no_seal_key"
	// CannotTypeEnvironmentOnly means it may be set nowhere but the
	// environment, whether it is set there now or not.
	CannotTypeEnvironmentOnly = "environment_only"
)

// SecretState is where one secret an integration needs stands. It never
// carries the value.
type SecretState struct {
	Name, Label, Help string
	// Source is SecretFromEnvironment, SecretTyped or SecretNone.
	Source string
	// IsSet is whether there is a value a call can use. A typed one that
	// no longer opens is not set.
	IsSet bool
	// SetAt and SetBy are when and by whom a typed one was given.
	SetAt *time.Time
	SetBy *int64
	// Unreadable is set for a typed one that does not open with the seal
	// key the server has now: it has to be typed again.
	Unreadable bool
	// CannotType is "" when a parent may type it, else why not.
	CannotType string
}

// typedWhose binds a typed secret to its integration and name, so a sealed
// value copied to another row does not open. A person's lasting permission
// is bound as "<key>:<person id>", which never has this shape.
func typedWhose(key, name string) string { return "typed:" + key + ":" + name }

// ResolvedSecrets is an integration's secrets as a call uses them: the
// environment's where it has one, else what a parent typed, and where each
// stands. rows are the typed secrets kept; those of other integrations are
// passed over, so a list can load them once.
func ResolvedSecrets(d home.Deps, i *home.Integration, rows []store.IntegrationSecret) (outside.Secrets, []SecretState) {
	typed := map[string]string{}
	states := make([]SecretState, 0, len(i.Secrets))
	for _, declared := range i.Secrets {
		state := SecretState{Name: declared.Name, Label: declared.Label, Help: declared.Help, Source: SecretNone}
		if _, ok := d.Secrets.Get(i.Key, declared.Name); ok {
			state.Source, state.IsSet, state.CannotType = SecretFromEnvironment, true, CannotTypeEnvironment
			if declared.EnvOnly {
				state.CannotType = CannotTypeEnvironmentOnly
			}
			states = append(states, state)
			continue
		}
		if declared.EnvOnly {
			// A row under its name, however it got there, is not looked at.
			state.CannotType = CannotTypeEnvironmentOnly
			states = append(states, state)
			continue
		}
		if !d.Outside.CanSeal() {
			state.CannotType = CannotTypeNoSealKey
		}
		for n := range rows {
			row := &rows[n]
			if row.Key != i.Key || row.Name != declared.Name {
				continue
			}
			state.Source, state.SetAt, state.SetBy = SecretTyped, &row.SetAt, row.SetBy
			value, err := d.Outside.Open(typedWhose(i.Key, declared.Name), row.Sealed)
			if err != nil || !value.IsSet() {
				// The seal key changed, or there is none now: as good as
				// not there. Nothing about the value is logged.
				state.Unreadable = true
				break
			}
			state.IsSet = true
			typed[declared.Name] = value.Reveal()
		}
		states = append(states, state)
	}
	if len(typed) == 0 {
		return d.Secrets, states
	}
	return d.Secrets.With(i.Key, typed), states
}

// resolvedSecrets reads one integration's typed secrets and resolves them.
func resolvedSecrets(ctx context.Context, d home.Deps, i *home.Integration) (outside.Secrets, error) {
	if len(i.Secrets) == 0 {
		return d.Secrets, nil
	}
	rows, err := d.DB.IntegrationSecrets(ctx, i.Key)
	if err != nil {
		return outside.Secrets{}, fmt.Errorf("kit: secrets of %s: %w", i.Key, err)
	}
	secrets, _ := ResolvedSecrets(d, i, rows)
	return secrets, nil
}

// Why a typed secret cannot be kept.
var (
	// ErrSecretInEnvironment means the environment holds it.
	ErrSecretInEnvironment = errors.New("kit: the secret is set in the environment")
	// ErrSecretEnvironmentOnly means only the environment may hold it.
	ErrSecretEnvironmentOnly = errors.New("kit: the secret is set in the environment only")
	// ErrSecretInvalid means the value has a character a key cannot have.
	ErrSecretInvalid = errors.New("kit: the secret has a control character")
	// ErrNoSealKey means the server has no seal key.
	ErrNoSealKey = errors.New("kit: no " + outside.SealKeyEnv)
)

// SecretOf finds a secret an integration declares by name. store.ErrNotFound
// when it declares none of that name.
func SecretOf(i *home.Integration, name string) (home.Secret, error) {
	for _, s := range i.Secrets {
		if s.Name == name {
			return s, nil
		}
	}
	return home.Secret{}, fmt.Errorf("kit: secret %s of %s: %w", name, i.Key, store.ErrNotFound)
}

// hiddenRune is a character a key cannot have: a control character, or a
// format one such as a zero-width space or a right-to-left override.
func hiddenRune(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }

// SecretMaxLength is the most characters a typed secret may have.
const SecretMaxLength = 4096

// ErrSecretSize means the value is empty or longer than SecretMaxLength.
var ErrSecretSize = errors.New("kit: the secret is empty or too long")

// sealTyped checks and seals one typed secret for an integration. It is the
// one place that decides whether a value may be kept, for a key typed on its
// own and for keys sent with the settings. The value is never in an error.
func sealTyped(d home.Deps, i *home.Integration, name string, value outside.Secret) (string, error) {
	declared, err := SecretOf(i, name)
	if err != nil {
		return "", err
	}
	if declared.EnvOnly {
		return "", fmt.Errorf("kit: set secret %s of %s: %w", name, i.Key, ErrSecretEnvironmentOnly)
	}
	if _, ok := d.Secrets.Get(i.Key, name); ok {
		return "", fmt.Errorf("kit: set secret %s of %s: %w", name, i.Key, ErrSecretInEnvironment)
	}
	if n := utf8.RuneCountInString(value.Reveal()); n < 1 || n > SecretMaxLength {
		return "", fmt.Errorf("kit: set secret %s of %s: %w", name, i.Key, ErrSecretSize)
	}
	if strings.ContainsFunc(value.Reveal(), hiddenRune) {
		// Never the value in the error: only that there is such a character.
		return "", fmt.Errorf("kit: set secret %s of %s: %w", name, i.Key, ErrSecretInvalid)
	}
	if !d.Outside.CanSeal() {
		return "", fmt.Errorf("kit: set secret %s of %s: %w", name, i.Key, ErrNoSealKey)
	}
	sealed, err := d.Outside.Seal(typedWhose(i.Key, name), value)
	if err != nil {
		return "", fmt.Errorf("kit: set secret %s of %s: %w", name, i.Key, err)
	}
	return sealed, nil
}

// SealSecrets checks and seals the secrets sent with an integration's
// settings, by name in order, so nothing is kept unless every one may be:
// the first that may not be kept is the error, as SetSecret would give it.
// Nothing is written.
func SealSecrets(d home.Deps, i *home.Integration, values map[string]outside.Secret) ([]store.SealedSecret, error) {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	slices.Sort(names)
	out := make([]store.SealedSecret, 0, len(names))
	for _, name := range names {
		sealed, err := sealTyped(d, i, name, values[name])
		if err != nil {
			return nil, err
		}
		out = append(out, store.SealedSecret{Name: name, Sealed: sealed})
	}
	return out, nil
}

// SecretsSet records that secrets were typed together with an integration's
// settings, by whom and how they signed in, and does what any typed secret
// does: the notice of its failing is cleared and the access tokens held for
// it are dropped. Never a value, nor how long it is.
func SecretsSet(ctx context.Context, d home.Deps, i *home.Integration, names []string) error {
	if len(names) == 0 {
		return nil
	}
	if err := Clear(ctx, d, integrationNotice, i.Key); err != nil {
		return err
	}
	dropHeld(ctx, d, i)
	facts := []Fact{{Label: "integration", Value: i.Name}, {Label: "signed in", Value: signedInAs(ctx)}}
	for _, name := range names {
		facts = append(facts, Fact{Label: "key", Value: name})
	}
	return Record(ctx, d, Entry{
		Module: platformModule, Kind: "integration_secret", Subject: i.Key, Source: SourceAPI,
		Title: "Set keys", Started: d.Clock.Now(), Facts: facts,
	})
}

// SetSecret seals and keeps a secret a parent typed for an integration, in
// place of one typed before. ErrSecretInEnvironment when the environment
// holds it, ErrNoSealKey when nothing can be sealed, store.ErrNotFound for a
// name it does not declare. What was known about reaching the system is
// forgotten, as after a change of its settings, and any access token held
// for it is dropped. The value goes nowhere but the database, sealed.
func SetSecret(ctx context.Context, d home.Deps, i *home.Integration, name string, value outside.Secret) error {
	sealed, err := sealTyped(d, i, name, value)
	if err != nil {
		return err
	}
	var by *int64
	if who, ok := Actor(ctx); ok {
		by = &who
	}
	if err := d.DB.IntegrationSecretSet(ctx, i.Key, name, sealed, by); err != nil {
		return fmt.Errorf("kit: set secret %s of %s: %w", name, i.Key, err)
	}
	// The key is kept: the module hears of it whatever the record below does.
	Changed(ctx, d, i.Key)
	return secretChanged(ctx, d, i, name, "Set a key")
}

// ClearSecret forgets a secret a parent typed, whether or not the
// environment holds one now: an operator who moves a key into the
// environment can then remove the old typed row. store.ErrNotFound for a
// name it does not declare. Clearing one that was not typed is not an error.
func ClearSecret(ctx context.Context, d home.Deps, i *home.Integration, name string) error {
	if _, err := SecretOf(i, name); err != nil {
		return err
	}
	found, err := d.DB.IntegrationSecretClear(ctx, i.Key, name)
	if err != nil {
		return fmt.Errorf("kit: clear secret %s of %s: %w", name, i.Key, err)
	}
	if !found {
		return nil
	}
	Changed(ctx, d, i.Key)
	return secretChanged(ctx, d, i, name, "Cleared a key")
}

// SecretsCleared records that a change of an integration's address cleared
// the secrets typed for it, and drops what is held for it.
func SecretsCleared(ctx context.Context, d home.Deps, i *home.Integration, names []string) error {
	if len(names) == 0 {
		return nil
	}
	dropHeld(ctx, d, i)
	facts := []Fact{{Label: "integration", Value: i.Name}, {Label: "signed in", Value: signedInAs(ctx)}}
	for _, name := range names {
		facts = append(facts, Fact{Label: "key", Value: name})
	}
	return Record(ctx, d, Entry{
		Module: platformModule, Kind: "integration_secret", Subject: i.Key, Source: SourceAPI,
		Title: "Cleared typed keys", Started: d.Clock.Now(),
		Detail: "The address changed, so the keys typed for it were forgotten.", Facts: facts,
	})
}

// platformModule names the platform in the log.
const platformModule = "platform"

// secretChanged is what follows a typed secret being set or cleared: the
// check starts over, held tokens go, and the log says who did it and how
// they were signed in. Never the value, nor how long it is.
func secretChanged(ctx context.Context, d home.Deps, i *home.Integration, name, title string) error {
	if err := Clear(ctx, d, integrationNotice, i.Key); err != nil {
		return err
	}
	dropHeld(ctx, d, i)
	return Record(ctx, d, Entry{
		Module: platformModule, Kind: "integration_secret", Subject: i.Key, Source: SourceAPI,
		Title: title, Started: d.Clock.Now(),
		Facts: []Fact{
			{Label: "integration", Value: i.Name},
			{Label: "key", Value: name},
			{Label: "signed in", Value: signedInAs(ctx)},
		},
	})
}

// signedInAs says how the writer proved who they are, for the log.
func signedInAs(ctx context.Context) string {
	switch p := auth.From(ctx); {
	case p.Kind == auth.KindSSO:
		return "household sign-in"
	case FreshPIN(ctx):
		return "enrolled screen with the PIN"
	case p.Kind == auth.KindPIN:
		return "signed in at an enrolled screen"
	default:
		return string(p.Kind)
	}
}

// dropHeld forgets the access tokens held for an integration's accounts, so
// the next call is made with what is kept now.
func dropHeld(ctx context.Context, d home.Deps, i *home.Integration) {
	if i.OAuth == nil {
		return
	}
	accounts, err := d.DB.IntegrationAccounts(ctx, i.Key)
	if err != nil {
		if d.Log != nil {
			Log(ctx, d.Log).Warn("could not list accounts to drop their tokens", "integration", i.Key, "error", err)
		}
		return
	}
	for n := range accounts {
		d.Outside.DropAccess(accounts[n].ID)
	}
}
