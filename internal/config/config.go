// Package config reads the process configuration from the environment.
//
// Environment only, no config file: the same binary runs under air, in a
// container and in CI, and the environment is the one input all three share.
// Every variable is read here and nowhere else, so this file is the complete
// list of what the process can be told.
package config

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/webpush"
)

// minProxySecret is the shortest AUTH_SSO_PROXY_SECRET accepted. The secret
// is all that stands between a request and "I am a parent" on the route that
// skips forward-auth, so it has to be long enough not to be guessed.
const minProxySecret = 32

// Config is the validated process configuration.
type Config struct {
	// DatabaseURL is the Postgres DSN. Required.
	DatabaseURL string
	// ListenAddr is where the HTTP server binds.
	ListenAddr string
	// LogFormat is "text" for a terminal or "json" for a log pipeline.
	LogFormat string
	// MigrateOnStart applies pending migrations before serving. Off in the
	// development loop (air restarts on every save, and a server that migrates
	// on boot turns an unfinished migration into an applied one) and on in
	// deployments.
	MigrateOnStart bool
	// WaitForMigrations makes a server that finds unapplied migrations wait
	// for someone to apply them instead of stopping. For the development
	// loop only: writing a migration restarts the server before it is
	// applied, and a server that stopped then stays down.
	WaitForMigrations bool
	// ShutdownTimeout bounds how long in-flight requests get to finish after the
	// drain. SHUTDOWN_TIMEOUT sets it; keep the stop grace period above it
	// plus the drain.
	ShutdownTimeout time.Duration
	// DrainDelay is how long readiness answers 503 after SIGTERM before the
	// listener closes, so a load balancer or orchestrator stops routing here
	// first. DRAIN_DELAY sets it. It is 0 by default: a single container has
	// nothing to wait for. A deployment behind an orchestrator sets it (the
	// Kubernetes manifests do) and gives the container a stop grace period
	// above it plus ShutdownTimeout.
	DrainDelay time.Duration

	// PublicURL is the address people reach the app at, used in enroll links
	// and QR codes. Defaults to http:// and the listen address.
	PublicURL string
	// Secrets are the tokens for outside systems: every INTEGRATION_<KEY>_<NAME>
	// variable. They are read here and nowhere else.
	Secrets outside.Secrets
	// SealKey is INTEGRATIONS_SEAL_KEY: the key the permissions people give
	// to outside systems are sealed with before they are kept. Empty means
	// no such system can be connected.
	SealKey string
	// MockYNABURL is MOCK_YNAB_URL: where the stand-in YNAB (cmd/mock) is.
	// Empty, the default, means the real YNAB. Set, every call to YNAB, and
	// the address a parent is sent to for sign-in, goes there instead, so
	// it has to be an address the browser can reach. For development only.
	MockYNABURL string
	// MockGoogleURL is MOCK_GOOGLE_URL: where the stand-in Google Calendar
	// (cmd/mock) is, with the same rules as MockYNABURL.
	MockGoogleURL string
	// MockImmichURL is MOCK_IMMICH_URL: where the stand-in Immich (cmd/mock)
	// is. Set, the Immich address defaults to one the app reroutes there and
	// the API key is a made-up one, never the environment's.
	MockImmichURL string
	// MockMealieURL is MOCK_MEALIE_URL: where the stand-in Mealie (cmd/mock)
	// is. Set, the Mealie address defaults to one the app reroutes there and
	// the API token is a made-up one, never the environment's.
	MockMealieURL string
	// MockHomeAssistantURL is MOCK_HOME_ASSISTANT_URL: where the stand-in Home
	// Assistant (cmd/mock) is. Set, the Home Assistant address defaults to one
	// the app reroutes there and the token is a made-up one, never the
	// environment's.
	MockHomeAssistantURL string
	// MockSpeechURL is MOCK_SPEECH_URL: where the stand-in speech service
	// (cmd/mock) is. Set, the speech address defaults to one the app reroutes
	// there. It has no secret.
	MockSpeechURL string
	// MockHearURL is MOCK_HEAR_URL: where the stand-in hearing service
	// (cmd/mock) is. Set, the hearing address defaults to one the app
	// reroutes there. It has no secret.
	MockHearURL string
	// MockReadURL is MOCK_READ_URL: where the stand-in reader (cmd/mock) is.
	// Set, the reader address defaults to one the app reroutes there. It has
	// no secret.
	MockReadURL string
	// MockStravaURL is MOCK_STRAVA_URL: where the stand-in Strava (cmd/mock)
	// is. Set, the app reroutes Strava's calls and its sign-in there.
	MockStravaURL string
	// MockSeerrURL is MOCK_SEERR_URL: where the stand-in Seerr (cmd/mock) is.
	// Set, the Seerr address defaults to one the app reroutes there and the API key is a
	// made-up one, never the environment's.
	MockSeerrURL string
	// MockPublicURL is MOCK_PUBLIC_URL: the address a browser reaches the
	// stand-ins at, when it is not the one the app calls (the app reaches
	// them on a container network, the browser through a published port or
	// a proxy). Empty means the browser is sent to MockYNABURL and
	// MockGoogleURL themselves. It changes nothing unless one of them is set.
	MockPublicURL string
	// CookieSecure marks the session cookies Secure. Set it when the app is
	// served over HTTPS.
	CookieSecure bool
	// Env is APP_ENV: "production" (the default), "dev" or "test". Only dev
	// and test may fix the clock.
	Env string
	// ClockFixed stops the clock at one instant, for development and
	// screenshots only, and is refused unless Env is dev or test: sessions,
	// lockouts and codes would never expire. Zero means the real clock.
	ClockFixed time.Time

	// SSOEnabled honors the sign-in proxy's headers. It needs
	// TrustedProxies and SSOProxySecret.
	SSOEnabled bool
	// TrustedProxies are the networks a reverse proxy connects from. Only a
	// peer inside one has its X-Forwarded-For read, for every use of the
	// client address (rate limits, claims, the log), and only one inside one
	// may carry sign-in headers. Empty means the peer's own address is always
	// the client's.
	TrustedProxies []netip.Prefix
	// SSOProxySecret is the value the proxy sends in SSOSecretHeader on the
	// route that has passed forward-auth.
	SSOProxySecret  string
	SSOSecretHeader string
	SSOUserHeader   string
	SSOGroupsHeader string
	// SSOParentGroup is the group whose members are parents.
	SSOParentGroup string

	// PinIdleTimeout ends a PIN session nobody has touched.
	PinIdleTimeout time.Duration
	// PinMaxAge ends a PIN session whatever happens.
	PinMaxAge time.Duration
}

// The bounds of SHUTDOWN_TIMEOUT. Under a second cuts requests off; over five
// minutes outlasts any grace period an orchestrator gives.
const (
	MinShutdownTimeout = time.Second
	MaxShutdownTimeout = 5 * time.Minute
)

// MaxDrainDelay is the longest DRAIN_DELAY. Past a minute the drain would use
// up any grace period an orchestrator gives.
const MaxDrainDelay = time.Minute

// DefaultDrainDelay is no drain. Behind an orchestrator, set DRAIN_DELAY long
// enough for it to see the failing readiness probe and stop routing here.
const DefaultDrainDelay time.Duration = 0

// ErrNoDatabaseURL is returned when DATABASE_URL is unset.
var ErrNoDatabaseURL = errors.New("config: DATABASE_URL is required")

// Migrate is what the schema command needs: the database and how to log.
// Nothing else, so an init container that only migrates is not handed, or
// refused for lacking, the app's secrets.
type Migrate struct {
	// DatabaseURL is the Postgres DSN. Required.
	DatabaseURL string
	// LogFormat is "text" or "json".
	LogFormat string
}

// MigrateFromEnv reads and validates only what homedashboard-migrate uses.
func MigrateFromEnv() (Migrate, error) {
	m := Migrate{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		LogFormat:   getenv("LOG_FORMAT", "text"),
	}
	if m.DatabaseURL == "" {
		return Migrate{}, ErrNoDatabaseURL
	}
	if m.LogFormat != "text" && m.LogFormat != "json" {
		return Migrate{}, fmt.Errorf("config: LOG_FORMAT must be text or json, got %q", m.LogFormat)
	}
	return m, nil
}

// The values of APP_ENV. Production is the default, so a deployment that
// says nothing gets the strict rules.
const (
	EnvProduction = "production"
	EnvDev        = "dev"
	EnvTest       = "test"
)

// FromEnv reads and validates the configuration.
func FromEnv() (Config, error) {
	cfg := Config{
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		ListenAddr:      getenv("LISTEN_ADDR", "127.0.0.1:8080"),
		LogFormat:       getenv("LOG_FORMAT", "text"),
		SSOProxySecret:  os.Getenv("AUTH_SSO_PROXY_SECRET"),
		SSOSecretHeader: getenv("AUTH_SSO_SECRET_HEADER", "X-HD-Proxy-Secret"),
		SSOUserHeader:   getenv("AUTH_SSO_USER_HEADER", "X-authentik-username"),
		SSOGroupsHeader: getenv("AUTH_SSO_GROUPS_HEADER", "X-authentik-groups"),
		SSOParentGroup:  getenv("AUTH_SSO_PARENT_GROUP", "dashboard-parents"),
	}
	cfg.Secrets = outside.SecretsFromEnv(os.Environ())
	cfg.SealKey = os.Getenv(outside.SealKeyEnv)
	if _, err := outside.NewRuntime("", cfg.SealKey); err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	if key, isSet := cfg.Secrets.Get(webpush.IntegrationKey, webpush.SecretVAPIDKey); isSet {
		if _, err := webpush.ParseKey(key.Reveal()); err != nil {
			return Config{}, fmt.Errorf("config: %w", err)
		}
	}
	if cfg.DatabaseURL == "" {
		return Config{}, ErrNoDatabaseURL
	}
	if cfg.LogFormat != "text" && cfg.LogFormat != "json" {
		return Config{}, fmt.Errorf("config: LOG_FORMAT must be text or json, got %q", cfg.LogFormat)
	}

	var err error
	if cfg.MockYNABURL, err = parseMockURL("MOCK_YNAB_URL"); err != nil {
		return Config{}, err
	}
	if cfg.MockGoogleURL, err = parseMockURL("MOCK_GOOGLE_URL"); err != nil {
		return Config{}, err
	}
	if cfg.MockImmichURL, err = parseMockURL("MOCK_IMMICH_URL"); err != nil {
		return Config{}, err
	}
	if cfg.MockMealieURL, err = parseMockURL("MOCK_MEALIE_URL"); err != nil {
		return Config{}, err
	}
	if cfg.MockHomeAssistantURL, err = parseMockURL("MOCK_HOME_ASSISTANT_URL"); err != nil {
		return Config{}, err
	}
	if cfg.MockSpeechURL, err = parseMockURL("MOCK_SPEECH_URL"); err != nil {
		return Config{}, err
	}
	if cfg.MockHearURL, err = parseMockURL("MOCK_HEAR_URL"); err != nil {
		return Config{}, err
	}
	if cfg.MockReadURL, err = parseMockURL("MOCK_READ_URL"); err != nil {
		return Config{}, err
	}
	if cfg.MockStravaURL, err = parseMockURL("MOCK_STRAVA_URL"); err != nil {
		return Config{}, err
	}
	if cfg.MockSeerrURL, err = parseMockURL("MOCK_SEERR_URL"); err != nil {
		return Config{}, err
	}
	if cfg.MockPublicURL, err = parseMockURL("MOCK_PUBLIC_URL"); err != nil {
		return Config{}, err
	}
	if cfg.MigrateOnStart, err = parseBool("MIGRATE_ON_START"); err != nil {
		return Config{}, err
	}
	if cfg.WaitForMigrations, err = parseBool("WAIT_FOR_MIGRATIONS"); err != nil {
		return Config{}, err
	}
	if cfg.CookieSecure, err = parseBool("COOKIE_SECURE"); err != nil {
		return Config{}, err
	}
	if cfg.SSOEnabled, err = parseBool("AUTH_SSO_ENABLED"); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = parseDuration("SHUTDOWN_TIMEOUT", 15*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout < MinShutdownTimeout || cfg.ShutdownTimeout > MaxShutdownTimeout {
		return Config{}, fmt.Errorf("config: SHUTDOWN_TIMEOUT must be between %s and %s, got %s",
			MinShutdownTimeout, MaxShutdownTimeout, cfg.ShutdownTimeout)
	}
	if cfg.DrainDelay, err = parseDrainDelay(); err != nil {
		return Config{}, err
	}
	if cfg.PinIdleTimeout, err = parseDuration("PIN_IDLE_TIMEOUT", 5*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.PinMaxAge, err = parseDuration("PIN_MAX_AGE", 30*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.TrustedProxies, err = parsePrefixes("AUTH_TRUSTED_PROXIES"); err != nil {
		return Config{}, err
	}
	cfg.Env = getenv("APP_ENV", EnvProduction)
	switch cfg.Env {
	case EnvProduction, EnvDev, EnvTest:
	default:
		return Config{}, fmt.Errorf("config: APP_ENV must be %s, %s or %s, got %q", EnvProduction, EnvDev, EnvTest, cfg.Env)
	}
	if cfg.ClockFixed, err = parseTime("CLOCK_FIXED"); err != nil {
		return Config{}, err
	}
	if !cfg.ClockFixed.IsZero() && cfg.Env == EnvProduction {
		return Config{}, fmt.Errorf("config: CLOCK_FIXED stops the clock, so sessions and lockouts never expire; it needs APP_ENV=%s or %s", EnvDev, EnvTest)
	}
	if cfg.PublicURL, err = parsePublicURL(cfg.ListenAddr); err != nil {
		return Config{}, err
	}

	// The proxy's headers say "this is a parent". Without a trusted source
	// and a secret only the proxy knows, anyone who can reach the port could
	// say it too, so refuse to start half-configured.
	if cfg.SSOEnabled {
		if len(cfg.SSOProxySecret) < minProxySecret {
			return Config{}, fmt.Errorf(
				"config: AUTH_SSO_ENABLED needs AUTH_SSO_PROXY_SECRET of at least %d characters", minProxySecret)
		}
		if len(cfg.TrustedProxies) == 0 {
			return Config{}, errors.New("config: AUTH_SSO_ENABLED needs AUTH_TRUSTED_PROXIES")
		}
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// parseBool reads a switch that is off unless set. It refuses a value it
// cannot read rather than treating it as false: MIGRATE_ON_START=ture
// silently meaning "no" is how a deploy ships without its schema.
func parseBool(key string) (bool, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || raw == "" {
		return false, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("config: %s: %w", key, err)
	}
	return v, nil
}

func parseDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("config: %s: %w", key, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("config: %s must be positive, got %s", key, raw)
	}
	return d, nil
}

// parseDrainDelay reads DRAIN_DELAY. Unlike the other durations, 0 is allowed:
// it means no drain.
func parseDrainDelay() (time.Duration, error) {
	raw := os.Getenv("DRAIN_DELAY")
	if raw == "" {
		return DefaultDrainDelay, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("config: DRAIN_DELAY: %w", err)
	}
	if d < 0 || d > MaxDrainDelay {
		return 0, fmt.Errorf("config: DRAIN_DELAY must be between 0s and %s, got %s", MaxDrainDelay, d)
	}
	return d, nil
}

// parsePrefixes reads a comma-separated list of networks. A bare address is
// that one host.
func parsePrefixes(key string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for part := range strings.SplitSeq(os.Getenv(key), ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if addr, err := netip.ParseAddr(part); err == nil {
			out = append(out, netip.PrefixFrom(addr, addr.BitLen()))
			continue
		}
		prefix, err := netip.ParsePrefix(part)
		if err != nil {
			return nil, fmt.Errorf("config: %s: %q is not an address or a network", key, part)
		}
		if prefix.Bits() == 0 {
			return nil, fmt.Errorf("config: %s: %q would trust every address; name the proxy's network", key, part)
		}
		out = append(out, prefix.Masked())
	}
	return out, nil
}

func parseTime(key string) (time.Time, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("config: %s must be RFC 3339, such as 2026-12-14T10:05:00-06:00: %w", key, err)
	}
	return t, nil
}

// parsePublicURL reads PUBLIC_URL, falling back to the listen address. An
// address that binds every interface names no host a browser could use, so
// the fallback says localhost.
func parsePublicURL(listenAddr string) (string, error) {
	raw := strings.TrimRight(os.Getenv("PUBLIC_URL"), "/")
	if raw == "" {
		host := listenAddr
		switch {
		case strings.HasPrefix(host, ":"):
			host = "localhost" + host
		case strings.HasPrefix(host, "0.0.0.0:"):
			host = "localhost" + strings.TrimPrefix(host, "0.0.0.0")
		case strings.HasPrefix(host, "[::]:"):
			host = "localhost" + strings.TrimPrefix(host, "[::]")
		}
		return "http://" + host, nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("config: PUBLIC_URL must be an http or https address, got %q", raw)
	}
	return raw, nil
}

// MockURL is the address of the stand-in whose variable this is
// ("MOCK_YNAB_URL"), empty when it is off or the variable is not one.
func (c Config) MockURL(variable string) string {
	switch variable {
	case "MOCK_YNAB_URL":
		return c.MockYNABURL
	case "MOCK_GOOGLE_URL":
		return c.MockGoogleURL
	case "MOCK_IMMICH_URL":
		return c.MockImmichURL
	case "MOCK_MEALIE_URL":
		return c.MockMealieURL
	case "MOCK_SPEECH_URL":
		return c.MockSpeechURL
	case "MOCK_HEAR_URL":
		return c.MockHearURL
	case "MOCK_READ_URL":
		return c.MockReadURL
	case "MOCK_STRAVA_URL":
		return c.MockStravaURL
	case "MOCK_SEERR_URL":
		return c.MockSeerrURL
	case "MOCK_HOME_ASSISTANT_URL":
		return c.MockHomeAssistantURL
	}
	return ""
}

// parseMockURL reads the address of a stand-in: unset is off, and a value
// has to be an http address with a host and nothing after it.
func parseMockURL(key string) (string, error) {
	raw := strings.TrimRight(os.Getenv(key), "/")
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" || u.RawQuery != "" {
		return "", fmt.Errorf("config: %s must be an http address like http://127.0.0.1:8501", key)
	}
	return raw, nil
}
