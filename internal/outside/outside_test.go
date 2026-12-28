package outside_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/outside"
)

func TestASecretCannotBePrinted(t *testing.T) {
	t.Parallel()
	secret := outside.NewSecret("sesame")
	raw, err := json.Marshal(map[string]any{"token": secret})
	if err != nil {
		t.Fatal(err)
	}
	var logged strings.Builder
	slog.New(slog.NewTextHandler(&logged, nil)).Info("connecting", "token", secret)
	for name, text := range map[string]string{
		"%v": fmt.Sprintf("%v", secret), "%+v": fmt.Sprintf("%+v", struct{ T outside.Secret }{secret}),
		"%#v": fmt.Sprintf("%#v", secret), "String": secret.String(), "padded": fmt.Sprintf("%10s|%q", secret, secret),
		"json": string(raw), "slog": logged.String(),
	} {
		if strings.Contains(text, "sesame") {
			t.Errorf("%s shows the secret: %s", name, text)
		}
	}
	if secret.Reveal() != "sesame" || !secret.IsSet() || outside.NewSecret("").IsSet() {
		t.Fatal("a secret does not give its value to the one caller that asks")
	}
}

func TestSecretsComeFromTheEnvironmentByName(t *testing.T) {
	t.Parallel()
	secrets := outside.SecretsFromEnv([]string{
		"INTEGRATION_HOME_ASSISTANT_TOKEN=sesame",
		"INTEGRATION_STRAVA_CLIENT_SECRET=",
		"DATABASE_URL=postgres://elsewhere",
		"malformed",
	})
	if got, ok := secrets.Get("home_assistant", "TOKEN"); !ok || got.Reveal() != "sesame" {
		t.Fatalf("home assistant's token: %v, %v", got, ok)
	}
	if _, ok := secrets.Get("strava", "CLIENT_SECRET"); ok {
		t.Fatal("an empty variable counts as given")
	}
	missing := secrets.Missing("strava", []string{"CLIENT_SECRET", "CLIENT_ID"})
	if !slices.Equal(missing, []string{"INTEGRATION_STRAVA_CLIENT_ID", "INTEGRATION_STRAVA_CLIENT_SECRET"}) {
		t.Fatalf("missing: %v", missing)
	}
	if got := secrets.Missing("home_assistant", []string{"TOKEN"}); got != nil {
		t.Fatalf("missing for one that has everything: %v", got)
	}
	if !outside.ValidKey("home_assistant") || outside.ValidKey("Home Assistant") || outside.ValidKey("") {
		t.Fatal("ValidKey")
	}
}

// chainOf lists every error in a chain, so a red run names the one that
// was not wanted.
func chainOf(err error) string {
	switch wrapped := err.(type) { //nolint:errorlint // walking the whole tree on purpose
	case nil:
		return ""
	case interface{ Unwrap() []error }:
		var parts []string
		for _, inner := range wrapped.Unwrap() {
			parts = append(parts, chainOf(inner))
		}
		return fmt.Sprintf("%T(%s)", err, strings.Join(parts, ", "))
	case interface{ Unwrap() error }:
		return fmt.Sprintf("%T > %s", err, chainOf(wrapped.Unwrap()))
	}
	return fmt.Sprintf("%T", err)
}

// dialState says whether the test's own server takes a connection right now,
// to tell a server that went away from a dial that failed on its own.
func dialState(address string) string {
	conn, err := (&net.Dialer{Timeout: time.Second}).DialContext(context.Background(), "tcp", address)
	if err != nil {
		return "a direct dial to " + address + " failed: " + err.Error()
	}
	_ = conn.Close()
	return "a direct dial to " + address + " works"
}

func TestTheClientTellsThreeFailuresApartAndNamesNoSecret(t *testing.T) {
	t.Parallel()
	system := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			if r.Header.Get("Authorization") != "Bearer sesame" || r.Header.Get("User-Agent") != "homedashboard/test" ||
				r.Header.Get("X-Api-Key") != "second" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"temperature": 21}`))
		case "/words":
			_, _ = w.Write([]byte(`not json`))
		case "/broken":
			w.WriteHeader(http.StatusBadGateway)
		default:
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	t.Cleanup(system.Close)
	client := outside.NewClient("test")
	conn := outside.NewConn("home_assistant", map[string]string{"url": system.URL},
		outside.SecretsOf(map[string]map[string]string{"home_assistant": {"TOKEN": "sesame"}}), client)
	ctx := t.Context()

	var reading struct {
		Temperature int `json:"temperature"`
	}
	err := conn.HTTP.JSON(ctx, outside.Call{
		URL: conn.Setting("url") + "/ok", Bearer: conn.Secret("TOKEN"), Header: http.Header{"X-Api-Key": {"second"}},
	}, &reading)
	if err != nil || reading.Temperature != 21 {
		t.Fatalf("a good call: %+v, %v", reading, err)
	}

	for path, want := range map[string]error{
		"/words": outside.ErrUnreachable, "/broken": outside.ErrUnreachable, "/who?key=sesame": outside.ErrRefused,
	} {
		err := client.JSON(ctx, outside.Call{URL: system.URL + path, Bearer: conn.Secret("TOKEN")}, &reading)
		if !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v\nchain: %s\n%s", path, err, want, chainOf(err), dialState(system.Listener.Addr().String()))
		}
		if strings.Contains(err.Error(), "sesame") {
			t.Errorf("%s: the error names the secret: %v", path, err)
		}
	}

	// Nobody there, and an address that is not one. Port 1 on 127.0.0.1 is
	// refused: a freed ephemeral port could be taken by a parallel test before
	// this dial, and Linux never hands out listen(0) ports below 32768.
	if err := client.JSON(ctx, outside.Call{URL: "http://127.0.0.1:1/ok?key=sesame"}, nil); !errors.Is(err, outside.ErrUnreachable) ||
		strings.Contains(err.Error(), "sesame") {
		t.Errorf("a dead system: %v", err)
	}
	for _, address := range []string{"", "ha.local", "ftp://ha.local"} {
		if err := client.JSON(ctx, outside.Call{URL: address}, nil); !errors.Is(err, outside.ErrNotConfigured) {
			t.Errorf("%q: %v, want ErrNotConfigured", address, err)
		}
	}
}

// A caller that gave up is still known as one through the failure, and the
// failure still quotes no key.
func TestACanceledCallKeepsItsCancel(t *testing.T) {
	t.Parallel()
	system := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("{}")) }))
	t.Cleanup(system.Close)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := outside.NewClient("test").JSON(ctx, outside.Call{URL: system.URL + "/ok?key=sesame"}, nil)
	if !errors.Is(err, outside.ErrUnreachable) || !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "sesame") {
		t.Fatalf("a canceled call: %v", err)
	}
}

func TestAFailedConnectAndATooLargeAnswerHaveTheirOwnValues(t *testing.T) {
	t.Parallel()
	big := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(make([]byte, 5<<20))
	}))
	t.Cleanup(big.Close)
	// Port 1 on 127.0.0.1 is refused and below the ephemeral range, so no
	// parallel test's listener can answer there (a freed port could be taken).
	gone := "http://127.0.0.1:1"

	tests := []struct {
		name     string
		url      string
		want     error
		notWant  error
		wantText string
	}{
		{"nothing listening", gone + "/x", outside.ErrNoAnswer, outside.ErrTooBig, gone},
		{"an answer past the cap", big.URL + "/x", outside.ErrTooBig, outside.ErrNoAnswer, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := outside.NewClient("test").Bytes(t.Context(), outside.Call{URL: tt.url})
			if !errors.Is(err, tt.want) || !errors.Is(err, outside.ErrUnreachable) || errors.Is(err, tt.notWant) {
				t.Fatalf("got %v", err)
			}
			if strings.Contains(tt.want.Error(), "127.0.0.1") {
				t.Fatalf("the value carries an address: %v", tt.want)
			}
		})
	}
}
