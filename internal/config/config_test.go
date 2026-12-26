package config

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/webpush"
)

// clearEnv empties every variable FromEnv reads, so a test starts from the
// defaults whatever the developer's shell exports.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"DATABASE_URL", "LISTEN_ADDR", "LOG_FORMAT", "MIGRATE_ON_START", "PUBLIC_URL", "COOKIE_SECURE",
		"CLOCK_FIXED", "APP_ENV", "AUTH_SSO_ENABLED", "AUTH_TRUSTED_PROXIES", "AUTH_SSO_PROXY_SECRET",
		"AUTH_SSO_SECRET_HEADER", "AUTH_SSO_USER_HEADER", "AUTH_SSO_GROUPS_HEADER", "AUTH_SSO_PARENT_GROUP",
		"PIN_IDLE_TIMEOUT", "PIN_MAX_AGE", "SHUTDOWN_TIMEOUT", "DRAIN_DELAY", "MOCK_YNAB_URL", "MOCK_GOOGLE_URL", "MOCK_IMMICH_URL", "MOCK_SEERR_URL", "MOCK_HOME_ASSISTANT_URL", "MOCK_PUBLIC_URL",
		"MOCK_MEALIE_URL", "MOCK_SPEECH_URL", "MOCK_HEAR_URL", "MOCK_READ_URL", "MOCK_STRAVA_URL",
		"INTEGRATIONS_SEAL_KEY", "INTEGRATION_WEBPUSH_VAPID_KEY",
	} {
		t.Setenv(key, "")
	}
	t.Setenv("DATABASE_URL", "postgres://x")
}

func TestFromEnvRequiresDatabaseURL(t *testing.T) {
	// Not parallel: it sets environment variables.
	clearEnv(t)
	t.Setenv("DATABASE_URL", "")
	if _, err := FromEnv(); !errors.Is(err, ErrNoDatabaseURL) {
		t.Fatalf("want ErrNoDatabaseURL, got %v", err)
	}
}

func TestFromEnvDefaults(t *testing.T) {
	// Not parallel: it sets environment variables.
	clearEnv(t)
	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != "127.0.0.1:8080" || cfg.LogFormat != "text" || cfg.MigrateOnStart {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.PublicURL != "http://127.0.0.1:8080" {
		t.Errorf("PublicURL = %q, want the listen address", cfg.PublicURL)
	}
	if cfg.CookieSecure || cfg.SSOEnabled || !cfg.ClockFixed.IsZero() || len(cfg.TrustedProxies) != 0 {
		t.Errorf("auth should be off by default: %+v", cfg)
	}
	if cfg.PinIdleTimeout != 5*time.Minute || cfg.PinMaxAge != 30*time.Minute {
		t.Errorf("PIN timeouts = %s and %s", cfg.PinIdleTimeout, cfg.PinMaxAge)
	}
	if cfg.SSOSecretHeader != "X-HD-Proxy-Secret" || cfg.SSOUserHeader != "X-authentik-username" ||
		cfg.SSOGroupsHeader != "X-authentik-groups" || cfg.SSOParentGroup != "dashboard-parents" {
		t.Errorf("SSO header defaults: %+v", cfg)
	}
}

func TestFromEnvRefusesAnUnreadableBool(t *testing.T) {
	// Not parallel: it sets environment variables.
	for _, key := range []string{"MIGRATE_ON_START", "COOKIE_SECURE", "AUTH_SSO_ENABLED"} {
		t.Run(key, func(t *testing.T) {
			clearEnv(t)
			t.Setenv(key, "ture")
			if _, err := FromEnv(); err == nil {
				t.Fatalf("want an error for an unreadable %s", key)
			}
		})
	}
}

func TestFromEnvRefusesAnUnknownLogFormat(t *testing.T) {
	// Not parallel: it sets environment variables.
	clearEnv(t)
	t.Setenv("LOG_FORMAT", "yaml")
	if _, err := FromEnv(); err == nil {
		t.Fatal("want an error for LOG_FORMAT=yaml")
	}
}

const goodSecret = "0123456789abcdef0123456789abcdef"

func TestFromEnvRefusesSSOWithoutASecretOrProxies(t *testing.T) {
	// Not parallel: it sets environment variables.
	cases := []struct {
		name, secret, proxies, wantErr string
	}{
		{"no secret", "", "10.0.0.0/8", "AUTH_SSO_PROXY_SECRET"},
		{"a short secret", "too-short", "10.0.0.0/8", "AUTH_SSO_PROXY_SECRET"},
		{"no trusted proxies", goodSecret, "", "AUTH_TRUSTED_PROXIES"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("AUTH_SSO_ENABLED", "true")
			t.Setenv("AUTH_SSO_PROXY_SECRET", tc.secret)
			t.Setenv("AUTH_TRUSTED_PROXIES", tc.proxies)
			_, err := FromEnv()
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("want an error naming %s, got %v", tc.wantErr, err)
			}
		})
	}

	// The same values are fine while SSO is off.
	clearEnv(t)
	t.Setenv("AUTH_SSO_PROXY_SECRET", "too-short")
	if _, err := FromEnv(); err != nil {
		t.Fatalf("a short secret with SSO off should load: %v", err)
	}
}

func TestFromEnvReadsSSO(t *testing.T) {
	// Not parallel: it sets environment variables.
	clearEnv(t)
	t.Setenv("AUTH_SSO_ENABLED", "true")
	t.Setenv("AUTH_SSO_PROXY_SECRET", goodSecret)
	t.Setenv("AUTH_TRUSTED_PROXIES", "10.42.0.0/16, 192.168.1.7 ,fd00::/8")
	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(cfg.TrustedProxies))
	for _, p := range cfg.TrustedProxies {
		got = append(got, p.String())
	}
	if want := "10.42.0.0/16 192.168.1.7/32 fd00::/8"; strings.Join(got, " ") != want {
		t.Fatalf("TrustedProxies = %v, want %s", got, want)
	}

	t.Setenv("AUTH_TRUSTED_PROXIES", "the-proxy")
	if _, err := FromEnv(); err == nil {
		t.Fatal("a host name is not a network")
	}
}

func TestFromEnvReadsTheClockAndTimeouts(t *testing.T) {
	// Not parallel: it sets environment variables.
	clearEnv(t)
	t.Setenv("APP_ENV", "dev")
	t.Setenv("CLOCK_FIXED", "2026-12-14T10:05:00-06:00")
	t.Setenv("PIN_IDLE_TIMEOUT", "90s")
	t.Setenv("PIN_MAX_AGE", "1h")
	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC); !cfg.ClockFixed.Equal(want) {
		t.Errorf("ClockFixed = %v", cfg.ClockFixed)
	}
	if cfg.PinIdleTimeout != 90*time.Second || cfg.PinMaxAge != time.Hour {
		t.Errorf("PIN timeouts = %s and %s", cfg.PinIdleTimeout, cfg.PinMaxAge)
	}

	for key, bad := range map[string]string{
		"CLOCK_FIXED":      "next Monday",
		"PIN_IDLE_TIMEOUT": "five minutes",
		"PIN_MAX_AGE":      "-1m",
	} {
		t.Run(key, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("APP_ENV", "dev")
			t.Setenv(key, bad)
			if _, err := FromEnv(); err == nil {
				t.Fatalf("want an error for %s=%q", key, bad)
			}
		})
	}
}

func TestFromEnvPublicURL(t *testing.T) {
	// Not parallel: it sets environment variables.
	cases := []struct {
		listen, public, want string
	}{
		{"127.0.0.1:8090", "", "http://127.0.0.1:8090"},
		{"0.0.0.0:8080", "", "http://localhost:8080"},
		{":8080", "", "http://localhost:8080"},
		{"0.0.0.0:8080", "https://home.example.test/", "https://home.example.test"},
	}
	for _, tc := range cases {
		clearEnv(t)
		t.Setenv("LISTEN_ADDR", tc.listen)
		t.Setenv("PUBLIC_URL", tc.public)
		cfg, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.PublicURL != tc.want {
			t.Errorf("listen %q, PUBLIC_URL %q: got %q, want %q", tc.listen, tc.public, cfg.PublicURL, tc.want)
		}
	}

	clearEnv(t)
	t.Setenv("PUBLIC_URL", "home.example.test")
	if _, err := FromEnv(); err == nil {
		t.Fatal("PUBLIC_URL without a scheme should be refused")
	}
}

// A stand-in is off unless its variable is set, and a value that is not an
// address is refused. The two are read the same way and do not touch each other.
func TestMockURLs(t *testing.T) {
	// Not parallel: it sets environment variables.
	for _, mock := range []struct {
		env   string
		read  func(Config) string
		other func(Config) string
	}{
		{"MOCK_YNAB_URL", func(c Config) string { return c.MockYNABURL }, func(c Config) string { return c.MockGoogleURL }},
		{"MOCK_GOOGLE_URL", func(c Config) string { return c.MockGoogleURL }, func(c Config) string { return c.MockYNABURL }},
		{"MOCK_SEERR_URL", func(c Config) string { return c.MockSeerrURL }, func(c Config) string { return c.MockYNABURL }},
		{"MOCK_HOME_ASSISTANT_URL", func(c Config) string { return c.MockHomeAssistantURL }, func(c Config) string { return c.MockYNABURL }},
		{"MOCK_PUBLIC_URL", func(c Config) string { return c.MockPublicURL }, func(c Config) string { return c.MockYNABURL }},
		{"MOCK_HEAR_URL", func(c Config) string { return c.MockHearURL }, func(c Config) string { return c.MockSpeechURL }},
		{"MOCK_READ_URL", func(c Config) string { return c.MockReadURL }, func(c Config) string { return c.MockHearURL }},
		{"MOCK_STRAVA_URL", func(c Config) string { return c.MockStravaURL }, func(c Config) string { return c.MockYNABURL }},
	} {
		for _, tc := range []struct {
			name, value, want string
			bad               bool
		}{
			{name: "off", value: ""},
			{name: "an address", value: "http://127.0.0.1:8501", want: "http://127.0.0.1:8501"},
			{name: "a trailing slash", value: "http://127.0.0.1:8501/", want: "http://127.0.0.1:8501"},
			{name: "no scheme", value: "127.0.0.1:8501", bad: true},
			{name: "a path", value: "http://127.0.0.1:8501/v1", bad: true},
			{name: "not http", value: "ftp://127.0.0.1:8501", bad: true},
		} {
			t.Run(mock.env+" "+tc.name, func(t *testing.T) {
				clearEnv(t)
				t.Setenv(mock.env, tc.value)
				cfg, err := FromEnv()
				if (err != nil) != tc.bad || mock.read(cfg) != tc.want || mock.other(cfg) != "" {
					t.Fatalf("got %q, %v", mock.read(cfg), err)
				}
			})
		}
	}
}

func TestFromEnvShutdownTimeout(t *testing.T) {
	// Not parallel: it sets environment variables.
	for _, tc := range []struct {
		name, value string
		want        time.Duration
		bad         bool
	}{
		{"default", "", 15 * time.Second, false},
		{"set", "40s", 40 * time.Second, false},
		{"the least", "1s", time.Second, false},
		{"the most", "5m", 5 * time.Minute, false},
		{"under the least", "500ms", 0, true},
		{"over the most", "6m", 0, true},
		{"zero", "0s", 0, true},
		{"negative", "-5s", 0, true},
		{"not a duration", "soon", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("SHUTDOWN_TIMEOUT", tc.value)
			cfg, err := FromEnv()
			if tc.bad {
				if err == nil {
					t.Fatalf("want an error for SHUTDOWN_TIMEOUT=%q", tc.value)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.ShutdownTimeout != tc.want {
				t.Errorf("ShutdownTimeout = %s, want %s", cfg.ShutdownTimeout, tc.want)
			}
		})
	}
}

func TestFromEnvDrainDelay(t *testing.T) {
	// Not parallel: it sets environment variables.
	for _, tc := range []struct {
		name, value string
		want        time.Duration
		bad         bool
	}{
		{"default", "", 0, false},
		{"set", "8s", 8 * time.Second, false},
		{"none, as the dev loop sets it", "0", 0, false},
		{"none with a unit", "0s", 0, false},
		{"the most", "1m", time.Minute, false},
		{"over the most", "2m", 0, true},
		{"negative", "-1s", 0, true},
		{"not a duration", "soon", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("DRAIN_DELAY", tc.value)
			cfg, err := FromEnv()
			if tc.bad {
				if err == nil {
					t.Fatalf("want an error for DRAIN_DELAY=%q", tc.value)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.DrainDelay != tc.want {
				t.Errorf("DrainDelay = %s, want %s", cfg.DrainDelay, tc.want)
			}
		})
	}
}

func TestMigrateFromEnv(t *testing.T) {
	// Not parallel: it sets environment variables.
	tests := []struct {
		name    string
		env     map[string]string
		wantErr error
		wantMsg string
		wantFmt string
	}{
		{name: "database only", wantFmt: "text"},
		{
			name:    "sso on without a proxy secret",
			env:     map[string]string{"AUTH_SSO_ENABLED": "true", "AUTH_SSO_PROXY_SECRET": ""},
			wantFmt: "text",
		},
		{name: "json logs", env: map[string]string{"LOG_FORMAT": "json"}, wantFmt: "json"},
		{name: "missing database", env: map[string]string{"DATABASE_URL": ""}, wantErr: ErrNoDatabaseURL},
		{name: "bad log format", env: map[string]string{"LOG_FORMAT": "xml"}, wantMsg: "LOG_FORMAT"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			m, err := MigrateFromEnv()
			switch {
			case tt.wantErr != nil:
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("want %v, got %v", tt.wantErr, err)
				}
			case tt.wantMsg != "":
				if err == nil || !strings.Contains(err.Error(), tt.wantMsg) {
					t.Fatalf("want error with %q, got %v", tt.wantMsg, err)
				}
			default:
				if err != nil {
					t.Fatal(err)
				}
				if m.DatabaseURL != "postgres://x" || m.LogFormat != tt.wantFmt {
					t.Fatalf("got %+v", m)
				}
			}
		})
	}
}

func TestFromEnvReadsTrustedProxies(t *testing.T) {
	// Not parallel: it sets environment variables.
	cases := []struct {
		name, value string
		want        int
		wantErr     bool
	}{
		{"unset", "", 0, false},
		{"one network", "172.18.0.0/16", 1, false},
		{"a list with spaces", "172.18.0.0/16, 10.0.0.5 ,fd00::/8", 3, false},
		{"not a network", "proxy.local", 0, true},
		{"a bad mask", "10.0.0.0/33", 0, true},
		{"every IPv4 address", "0.0.0.0/0", 0, true},
		{"every IPv6 address", "::/0", 0, true},
		{"every address inside a list", "172.18.0.0/16,0.0.0.0/0", 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("AUTH_TRUSTED_PROXIES", tc.value)
			cfg, err := FromEnv()
			if (err != nil) != tc.wantErr || len(cfg.TrustedProxies) != tc.want {
				t.Fatalf("got %d ranges, err %v", len(cfg.TrustedProxies), err)
			}
		})
	}
}

// TestFromEnvFixedClockNeedsDevOrTest holds that a stopped clock, under which
// sessions and lockouts never expire, is refused outside dev and test.
func TestFromEnvFixedClockNeedsDevOrTest(t *testing.T) {
	// Not parallel: it sets environment variables.
	for _, tc := range []struct {
		name, env, clock string
		ok               bool
	}{
		{"production by default", "", "2026-12-14T10:05:00-06:00", false},
		{"production by name", "production", "2026-12-14T10:05:00-06:00", false},
		{"dev", "dev", "2026-12-14T10:05:00-06:00", true},
		{"test", "test", "2026-12-14T10:05:00-06:00", true},
		{"an environment no one named", "staging", "2026-12-14T10:05:00-06:00", false},
		{"production with the real clock", "production", "", true},
		{"nothing set", "", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("APP_ENV", tc.env)
			t.Setenv("CLOCK_FIXED", tc.clock)
			_, err := FromEnv()
			if (err == nil) != tc.ok {
				t.Fatalf("APP_ENV=%q CLOCK_FIXED=%q: err = %v, want ok = %v", tc.env, tc.clock, err, tc.ok)
			}
		})
	}
}

func TestFromEnvReadsTheKeyForNoticesOnPhones(t *testing.T) {
	// Not parallel: it sets environment variables.
	good, err := webpush.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, value string
		want        error
	}{
		{"not set", "", nil},
		{"a key from push-key", good, nil},
		{"not a key", "marker-not-a-key", webpush.ErrKey},
		{"one character short", good[:len(good)-1], webpush.ErrKey},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("INTEGRATION_WEBPUSH_VAPID_KEY", tc.value)
			_, err := FromEnv()
			if !errors.Is(err, tc.want) {
				t.Fatalf("FromEnv = %v, want %v", err, tc.want)
			}
			if err != nil && strings.Contains(err.Error(), tc.value) {
				t.Error("the refusal repeats the key")
			}
		})
	}
}
