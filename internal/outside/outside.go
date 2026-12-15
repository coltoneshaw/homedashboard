// Package outside is how the dashboard talks to systems that are not it:
// Home Assistant, a calendar, a budget. It holds the three things every such
// call needs, so no module invents them:
//
//   - Secrets: tokens and passwords, read from the environment at start and
//     nowhere else. A secret never reaches the database, a log line, an error
//     or a screen; the type prints as "[secret]".
//   - Conn: one outside system as a module is given it, with what a parent
//     set for it in Admin (an address, which calendars) and its secrets.
//   - Client: the one HTTP client, with a timeout, a size limit and the three
//     errors a caller can tell apart.
//
// A module declares the system it uses as a home.Integration, and reaches it
// with kit.Connect or, from a job, kit.Sync. docs/integrations.md is the
// scheme.
package outside

import (
	"errors"
	"log/slog"
	"regexp"
	"sort"
	"strings"
)

// EnvPrefix starts the name of every environment variable that holds a
// secret: INTEGRATION_<KEY>_<NAME>.
const EnvPrefix = "INTEGRATION_"

// The three ways reaching an outside system fails. A caller wraps them with
// %w; kit.Sync turns each into what Admin says.
var (
	// ErrNotConfigured means a secret or a setting it needs has not been
	// given. Nothing was sent.
	ErrNotConfigured = errors.New("outside: not configured")
	// ErrRefused means the system answered and said no to who we are: a
	// wrong or expired token.
	ErrRefused = errors.New("outside: refused")
	// ErrUnreachable means there was no usable answer: no route, a timeout,
	// a 500, a body that is not what was asked for.
	ErrUnreachable = errors.New("outside: unreachable")
)

// Secret is a token or a password. It can be compared and sent, and it
// cannot be printed: formatting, logging and JSON all give "[secret]".
type Secret struct{ value string }

const redacted = "[secret]"

// NewSecret wraps a value. Tests and the environment reader are its callers.
func NewSecret(value string) Secret { return Secret{value: value} }

// Reveal returns the value, to put in a request to the system it is for.
// Nothing else has a reason to call it.
func (s Secret) Reveal() string { return s.value }

// IsSet reports whether there is a value.
func (s Secret) IsSet() bool { return s.value != "" }

// String never shows the value.
func (Secret) String() string { return redacted }

// GoString never shows the value, for %#v.
func (Secret) GoString() string { return redacted }

// LogValue never shows the value.
func (Secret) LogValue() slog.Value { return slog.StringValue(redacted) }

// MarshalText never shows the value, for JSON and anything else that
// serialises.
func (Secret) MarshalText() ([]byte, error) { return []byte(redacted), nil }

// Secrets are every secret the process was started with, by integration key
// and name. The zero value has none.
type Secrets struct {
	// byName is every secret by the environment variable it came from.
	byName map[string]Secret
}

var keyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// ValidKey reports whether a key can name an integration: lower-case words
// joined by underscores, as in "home_assistant".
func ValidKey(key string) bool { return keyPattern.MatchString(key) }

// EnvName is the environment variable a secret is read from:
// EnvName("home_assistant", "TOKEN") is INTEGRATION_HOME_ASSISTANT_TOKEN.
func EnvName(key, name string) string {
	return EnvPrefix + strings.ToUpper(key) + "_" + strings.ToUpper(name)
}

// SecretsFromEnv reads the secrets out of an environment (os.Environ()). A
// variable is matched to an integration when one is asked for, so this keeps
// every INTEGRATION_ variable that has a value and nothing else.
func SecretsFromEnv(environ []string) Secrets {
	raw := map[string]Secret{}
	for _, pair := range environ {
		name, value, ok := strings.Cut(pair, "=")
		if ok && value != "" && strings.HasPrefix(name, EnvPrefix) {
			raw[name] = NewSecret(value)
		}
	}
	return Secrets{byName: raw}
}

// SecretsOf builds secrets by hand, for a test: key, then name, then value.
func SecretsOf(values map[string]map[string]string) Secrets {
	raw := map[string]Secret{}
	for key, named := range values {
		for name, value := range named {
			raw[EnvName(key, name)] = NewSecret(value)
		}
	}
	return Secrets{byName: raw}
}

// Get returns one integration's secret, and whether it was given.
func (s Secrets) Get(key, name string) (Secret, bool) {
	secret, ok := s.byName[EnvName(key, name)]
	return secret, ok && secret.IsSet()
}

// Missing returns the environment variables an integration needs and was
// not given, in order. The names are safe to show a parent: they say what to
// set, not what it is.
func (s Secrets) Missing(key string, names []string) []string {
	var missing []string
	for _, name := range names {
		if _, ok := s.Get(key, name); !ok {
			missing = append(missing, EnvName(key, name))
		}
	}
	sort.Strings(missing)
	return missing
}

// Conn is one outside system as the module that uses it is given it.
type Conn struct {
	// Key is the integration's key.
	Key string
	// HTTP is the client to reach it with.
	HTTP *Client

	settings map[string]string
	secrets  Secrets
}

// NewConn builds a connection from what a parent set and the process's
// secrets. kit.Connect is its caller.
func NewConn(key string, settings map[string]string, secrets Secrets, client *Client) *Conn {
	return &Conn{Key: key, HTTP: client, settings: settings, secrets: secrets}
}

// Setting returns what a parent set for one of the integration's fields in
// Admin, or its default: an address, a calendar's name. Never a secret.
func (c *Conn) Setting(field string) string { return c.settings[field] }

// Secret returns one of the integration's secrets. kit.Connect has already
// refused a connection that is missing one it declared.
func (c *Conn) Secret(name string) Secret {
	secret, _ := c.secrets.Get(c.Key, name)
	return secret
}
