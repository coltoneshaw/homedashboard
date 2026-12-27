// Package outside is how the dashboard talks to systems that are not it:
// Home Assistant, a calendar, a budget. It holds the three things every such
// call needs, so no module invents them:
//
//   - Secrets: tokens and passwords, read from the environment at start or,
//     when the environment has none, typed by a parent in Admin and kept
//     sealed by the kit. A secret never reaches a log line, an error or a
//     screen, and the database only sealed; the type prints as "[secret]".
//   - Conn: one outside system as a module is given it, with what a parent
//     set for it in Admin (an address, which calendars) and its secrets.
//   - Client: the one HTTP client, with a timeout, a size limit and the
//     errors a caller can tell apart.
//   - OAuth: sending a person to the system to give their permission, and
//     trading what comes back for tokens.
//   - Runtime: what the process holds between calls: the key lasting
//     permissions are sealed with, access tokens, who is watching.
//
// A module declares the system it uses as a home.Integration, and reaches it
// with kit.Connect or, from a job, kit.Sync. docs/integrations.md is the
// scheme.
package outside

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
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
	// ErrNoAnswer means the call never got an answer: the connection could
	// not be made or was dropped. A timeout is not this. It is always
	// wrapped with ErrUnreachable and carries no address.
	ErrNoAnswer = errors.New("outside: no connection")
	// ErrTooBig means the answer was longer than the most that is read. It
	// is always wrapped with ErrUnreachable and carries no address.
	ErrTooBig = errors.New("outside: answer too large")
	// ErrRevoked means the lasting permission a person gave is gone: they
	// took it back, it lapsed, or it cannot be read with the key the server
	// now has. Only connecting again mends it.
	ErrRevoked = errors.New("outside: permission revoked")
)

// refusal is a 401 or 403 from a system: what status said no, and the name
// of the permission it says is missing when it names one. It is ErrRefused.
type refusal struct {
	method, host string
	status       int
	permission   string
}

func (r refusal) Error() string {
	return fmt.Sprintf("outside: %s %s answered %d: %s", r.method, r.host, r.status, ErrRefused.Error()[len("outside: "):])
}

// Is makes a refusal match ErrRefused.
func (r refusal) Is(target error) bool { return target == ErrRefused }

// permissionTag finds "permission: asset.read" in an answer.
var permissionTag = regexp.MustCompile(`(?i)permission[:\s]+"?([a-zA-Z]+\.[a-zA-Z]+)\b`)

// permissionToken is exactly what a permission's name looks like.
var permissionToken = regexp.MustCompile(`^[a-z]{1,32}\.[a-z]{1,32}$`)

// permissionIn takes the name of a missing permission out of an answer's
// body, and nothing else of it: only a token of two lower-case words of 1 to
// 32 letters joined by one dot is ever kept.
func permissionIn(raw []byte) string {
	if len(raw) > 4096 {
		raw = raw[:4096]
	}
	found := permissionTag.FindSubmatch(raw)
	if len(found) < 2 || !permissionToken.Match(found[1]) {
		return ""
	}
	return string(found[1])
}

// RefusalOf says which status a refusal came with (401 or 403) and the name
// of the permission the system said was missing, "" when it named none.
// ok is false for an error that is not a refusal from an answer.
func RefusalOf(err error) (status int, permission string, ok bool) {
	var r refusal
	if errors.As(err, &r) {
		return r.status, r.permission, true
	}
	return 0, "", false
}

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
// serializes.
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

// With returns these secrets with one integration's given values in place of
// what it had. The others are kept, and so are these (nothing is changed in
// place).
func (s Secrets) With(key string, values map[string]string) Secrets {
	raw := make(map[string]Secret, len(s.byName)+len(values))
	maps.Copy(raw, s.byName)
	for name, value := range values {
		raw[EnvName(key, name)] = NewSecret(value)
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
	// AccountID and PersonID say whose connection this is, for a system
	// each person authorizes for themselves. Zero for one the household
	// reaches with a token.
	AccountID, PersonID int64

	// access gives the person's access token, a new one when fresh is set.
	access func(ctx context.Context, fresh bool) (Secret, error)

	settings map[string]string
	secrets  Secrets
}

// NewConn builds a connection from what a parent set and the process's
// secrets. kit.Connect is its caller.
func NewConn(key string, settings map[string]string, secrets Secrets, client *Client) *Conn {
	return &Conn{Key: key, HTTP: client, settings: settings, secrets: secrets}
}

// As returns the connection as one person's: calls made with JSON carry the
// access token access gives. kit.Connect is its caller.
func (c *Conn) As(accountID, personID int64, access func(ctx context.Context, fresh bool) (Secret, error)) *Conn {
	mine := *c
	mine.AccountID, mine.PersonID, mine.access = accountID, personID, access
	return &mine
}

// JSON makes a call as whoever the connection is. For a system a person
// authorized it carries their access token, and when the system refuses it
// once (it expired early, or was taken back and given again) it asks for a
// new one and tries a second time. For any other system it is HTTP.JSON.
func (c *Conn) JSON(ctx context.Context, call Call, out any) error {
	if c.access == nil {
		return c.HTTP.JSON(ctx, call, out)
	}
	token, err := c.access(ctx, false)
	if err != nil {
		return err
	}
	call.Bearer = token
	err = c.HTTP.JSON(ctx, call, out)
	if !errors.Is(err, ErrRefused) {
		return err
	}
	if token, err = c.access(ctx, true); err != nil {
		return err
	}
	call.Bearer = token
	return c.HTTP.JSON(ctx, call, out)
}

// Bytes is Client.Bytes for this connection: the body of an answer that is
// not JSON. It carries no person's token; a system read this way is public.
func (c *Conn) Bytes(ctx context.Context, call Call) ([]byte, error) {
	return c.HTTP.Bytes(ctx, call)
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

// Clip keeps at most so many characters of words an outside system sent, so
// a name of any length fits the column a module keeps it in.
func Clip(words string, most int) string {
	if runes := []rune(words); len(runes) > most {
		return string(runes[:most])
	}
	return words
}
