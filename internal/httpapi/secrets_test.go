package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A key a parent types for an outside system, through the whole server.
// Seerr is the system: one key (API_KEY) sent to the address a parent sets.

// typedKey is long and unlike anything else a log line holds, so finding it
// anywhere is a leak and not a chance.
const typedKey = "tk-5c1e7d9a3b8f40e6a2d4c7b9e1f3a5d8"

const (
	proxySecret = "0123456789abcdef0123456789abcdef"
	seerrSecret = "/api/v1/integrations/seerr/secrets/API_KEY"
)

type secretsWorld struct {
	*testServer
	logs    *apitest.LogBuffer
	answers []string
	// alex is a parent signed in at an enrolled screen; householdParent is
	// a parent the household sign-in names.
	alex, householdParent *apitest.Client
}

func newSecretsWorld(t *testing.T, opts ...apitest.Option) *secretsWorld {
	t.Helper()
	w := &secretsWorld{logs: &apitest.LogBuffer{}, testServer: &testServer{}}
	log := slog.New(slog.NewTextHandler(w.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	opts = append(opts, apitest.WithLog(log), apitest.WithAuth(func(cfg *auth.Config) {
		cfg.SSOEnabled = true
		cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
		cfg.SSOProxySecret = proxySecret
		cfg.SSOSecretHeader = "X-HD-Proxy-Secret"
		cfg.SSOUserHeader = "X-authentik-username"
		cfg.SSOGroupsHeader = "X-authentik-groups"
		cfg.SSOParentGroup = "dashboard-parents"
	}))
	w.Env = apitest.Start(t, func(p apitest.Parts) http.Handler {
		w.Server = New(Deps{
			Home: p.Home, Modules: p.Modules, Auth: p.Auth,
			UI: fstest.MapFS{"index.html": {Data: []byte(`<html></html>`)}},
		})
		w.Handler = w.Server.Handler()
		return w.Handler
	}, opts...)
	pinPeople(t, w.testServer)
	w.alex = w.AsParent(t)
	subject := "sam"
	if _, err := w.DB.PersonCreate(t.Context(), store.PersonParams{
		Name: "Sam", Initial: "S", Color: "#0c8599", Role: "parent", SSOSubject: &subject, SortOrder: 9, Active: true,
	}); err != nil {
		t.Fatal(err)
	}
	w.householdParent = w.Anonymous().With("X-HD-Proxy-Secret", proxySecret).
		With("X-authentik-username", subject).With("X-authentik-groups", "family|dashboard-parents")
	return w
}

// do sends a request and keeps the answer's body to search later.
func (w *secretsWorld) do(t *testing.T, c *apitest.Client, method, path string, body any) (int, string) {
	t.Helper()
	if method == http.MethodPost && strings.HasSuffix(path, "/test") {
		// Tests of a connection are limited to one every few seconds.
		w.Clock.Advance(2 * testGap)
	}
	resp := apitest.Do(t, c, method, path, body)
	raw, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	w.answers = append(w.answers, string(raw))
	return resp.StatusCode, string(raw)
}

// secret is where one secret of an integration stands, read as Admin does.
func (w *secretsWorld) secret(t *testing.T, key, name string) (wire.Integration, wire.IntegrationSecret) {
	t.Helper()
	status, body := w.do(t, w.alex, http.MethodGet, "/api/v1/integrations", nil)
	if status != http.StatusOK {
		t.Fatalf("list: %d %s", status, body)
	}
	list := apitest.Decode[wire.IntegrationList](t, &http.Response{Body: io.NopCloser(strings.NewReader(body))})
	for _, i := range list.Integrations {
		if i.Key != key {
			continue
		}
		for _, s := range i.Secrets {
			if s.Name == name {
				return i, s
			}
		}
	}
	t.Fatalf("no secret %s of %s", name, key)
	return wire.Integration{}, wire.IntegrationSecret{}
}

// leaks fails the test when the key is in any log line, answer, log entry
// or notice the server made.
func (w *secretsWorld) leaks(t *testing.T, value string) {
	t.Helper()
	if strings.Contains(w.logs.String(), value) {
		t.Error("the key is in the server's log")
	}
	for _, answer := range w.answers {
		if strings.Contains(answer, value) {
			t.Errorf("the key is in an answer: %s", answer)
		}
	}
	for _, table := range []string{"log_entries", "notices", "integrations", "integration_secrets"} {
		rows, err := store.QueryAll(t.Context(), w.DB, "read "+table, store.Value[string],
			`SELECT row_to_json(x)::text FROM `+table+` x`)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			if strings.Contains(row, value) {
				t.Errorf("the key is in %s: %s", table, row)
			}
		}
	}
}

// fakeSeerr is a Seerr that says who a key is, and keeps the last key it
// was sent.
func fakeSeerr(t *testing.T) (*httptest.Server, func() string) {
	t.Helper()
	var (
		mu   sync.Mutex
		last string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		mu.Lock()
		last = r.Header.Get("X-Api-Key")
		mu.Unlock()
		if r.Header.Get("X-Api-Key") == "" {
			rw.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(rw, `{"id":1}`)
	}))
	t.Cleanup(srv.Close)
	return srv, func() string {
		mu.Lock()
		defer mu.Unlock()
		return last
	}
}

func TestATypedKeyIsSealedSentAndNeverShown(t *testing.T) {
	t.Parallel()
	seerr, lastKey := fakeSeerr(t)
	w := newSecretsWorld(t)
	alexPinned := withPIN(w.alex, alexPIN)
	alex := w.Person(t, "Alex")

	if status, body := w.do(t, withPIN(w.alex, alexPIN), http.MethodPut, "/api/v1/integrations/seerr",
		wire.IntegrationInput{Settings: map[string]string{"address": seerr.URL}}); status != http.StatusOK {
		t.Fatalf("set the address: %d %s", status, body)
	}
	if i, s := w.secret(t, "seerr", "API_KEY"); s.Source != kit.SecretNone || s.IsSet || !s.CanType ||
		s.CannotTypeBecause != "" || s.Label != "API key" || i.State != kit.IntegrationNeedsSetup {
		t.Fatalf("before: %s %+v", i.State, s)
	}

	// A value too long is refused without being echoed.
	long := typedKey + strings.Repeat("x", 4096)
	if status, _ := w.do(t, alexPinned, http.MethodPut, seerrSecret, wire.IntegrationSecretInput{Value: long}); status != http.StatusUnprocessableEntity {
		t.Fatalf("a value too long: %d", status)
	}

	if status, body := w.do(t, alexPinned, http.MethodPut, seerrSecret, wire.IntegrationSecretInput{Value: typedKey}); status != http.StatusOK {
		t.Fatalf("type the key: %d %s", status, body)
	}
	i, s := w.secret(t, "seerr", "API_KEY")
	if s.Source != kit.SecretTyped || !s.IsSet || s.SetBy == nil || *s.SetBy != alex.ID || s.SetAt == nil ||
		!s.CanType || s.Failure != "" || i.State != kit.IntegrationConnected {
		t.Fatalf("typed: %s %+v", i.State, s)
	}
	// The module's call carries it.
	if status, body := w.do(t, w.alex, http.MethodPost, "/api/v1/integrations/seerr/check", nil); status != http.StatusOK {
		t.Fatalf("check: %d %s", status, body)
	}
	if lastKey() != typedKey {
		t.Fatal("Seerr was not sent the typed key")
	}
	if i, _ := w.secret(t, "seerr", "API_KEY"); i.State != kit.IntegrationConnected {
		t.Fatalf("after the check: %s", i.State)
	}
	// Typing it again checks it again, and the answer says so (once the gap
	// since the last test has passed).
	w.Clock.Advance(2 * testGap)
	if status, _ := w.do(t, alexPinned, http.MethodPut, seerrSecret, wire.IntegrationSecretInput{Value: typedKey}); status != http.StatusOK {
		t.Fatalf("type it again: %d", status)
	}
	if i, _ := w.secret(t, "seerr", "API_KEY"); i.State != kit.IntegrationConnected {
		t.Fatalf("after typing again: %s", i.State)
	}

	// Clear, and clear again.
	for range 2 {
		if status, body := w.do(t, alexPinned, http.MethodDelete, seerrSecret, nil); status != http.StatusOK {
			t.Fatalf("clear: %d %s", status, body)
		}
	}
	if i, s := w.secret(t, "seerr", "API_KEY"); s.Source != kit.SecretNone || s.IsSet || i.State != kit.IntegrationNeedsSetup {
		t.Fatalf("cleared: %s %+v", i.State, s)
	}

	// Settings that keep the address keep the key; a new address clears it.
	if status, _ := w.do(t, alexPinned, http.MethodPut, seerrSecret, wire.IntegrationSecretInput{Value: typedKey}); status != http.StatusOK {
		t.Fatalf("type it once more: %d", status)
	}
	moves := []struct {
		name    string
		address string
		cleared []string
	}{
		{"the same address", seerr.URL, nil},
		{"another address", "http://seerr.example", []string{"API_KEY"}},
	}
	for _, tc := range moves {
		status, body := w.do(t, withPIN(w.alex, alexPIN), http.MethodPut, "/api/v1/integrations/seerr",
			wire.IntegrationInput{Settings: map[string]string{"address": tc.address}})
		if status != http.StatusOK {
			t.Fatalf("%s: %d %s", tc.name, status, body)
		}
		got := apitest.Decode[wire.Integration](t, &http.Response{Body: io.NopCloser(strings.NewReader(body))})
		if strings.Join(got.SecretsCleared, ",") != strings.Join(tc.cleared, ",") {
			t.Errorf("%s: cleared %v, want %v", tc.name, got.SecretsCleared, tc.cleared)
		}
	}
	if _, s := w.secret(t, "seerr", "API_KEY"); s.Source != kit.SecretNone {
		t.Fatalf("after the address moved: %+v", s)
	}

	// Each set and clear is in Admin's log, with how the writer signed in.
	entries, err := w.DB.LogEntries(t.Context(), store.LogFilter{Levels: allLevels, Subject: "seerr", Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	said := map[string]bool{}
	for _, e := range entries {
		if e.Kind == "integration_secret" {
			said[e.Title] = true
			if e.Title != "Cleared typed keys" && !strings.Contains(mustJSON(t, e.Facts), "enrolled screen with the PIN") {
				t.Errorf("%q does not say how the writer signed in: %s", e.Title, mustJSON(t, e.Facts))
			}
		}
	}
	for _, want := range []string{"Set a key", "Cleared a key", "Cleared typed keys"} {
		if !said[want] {
			t.Errorf("no %q in the log", want)
		}
	}
	w.leaks(t, typedKey)
}

// Who may type a key: a parent signed in by PIN at a screen, a parent's PIN
// on the write, or a parent the household sign-in names. Everyone else,
// a token of any scope included, is refused.
func TestWhoMayTypeAKey(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	kid := w.Person(t, "Fi")
	bare := w.AsDevice(t)
	cases := []struct {
		name   string
		client *apitest.Client
		status int
		// parentNeeded is whether the 403 says a PIN would let it through.
		parentNeeded bool
	}{
		{"a kid at a screen", w.AsPerson(t, kid.ID), http.StatusForbidden, true},
		{"a bare screen without a PIN", bare, http.StatusForbidden, true},
		{"a bare screen with a parent's PIN", withPIN(bare, alexPIN), http.StatusOK, false},
		// A parent signed in by PIN: their session is the PIN behind it.
		{"an enrolled screen parent without the PIN", w.alex, http.StatusOK, false},
		{"an enrolled screen parent with the PIN", withPIN(w.alex, alexPIN), http.StatusOK, false},
		{"an enrolled screen parent with a wrong PIN", withPIN(w.alex, wrongPIN), http.StatusUnauthorized, false},
		{"an enrolled screen parent with a kid's PIN", withPIN(w.alex, fiPIN), http.StatusForbidden, false},
		{"a parent signed in through the household sign-in, with no screen", w.householdParent, http.StatusOK, false},
		{"a kid signed in through the household sign-in", w.Anonymous().With("X-HD-Proxy-Secret", proxySecret).
			With("X-authentik-username", "nobody-linked").With("X-authentik-groups", "family"), http.StatusForbidden, false},
		{"an admin token", w.AsService(t, auth.ScopeAdmin), http.StatusForbidden, false},
	}
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		for _, tc := range cases {
			var body any
			if method == http.MethodPut {
				body = wire.IntegrationSecretInput{Value: typedKey}
			}
			status, answer := w.do(t, tc.client, method, seerrSecret, body)
			if status != tc.status {
				t.Errorf("%s %s: %d %s, want %d", method, tc.name, status, answer, tc.status)
				continue
			}
			if got := strings.Contains(answer, `"type":"`+kit.ParentNeeded+`"`); got != tc.parentNeeded {
				t.Errorf("%s %s: parent_needed %v, want %v: %s", method, tc.name, got, tc.parentNeeded, answer)
			}
		}
	}
	// The household sign-in's write says so in the log.
	entries, err := w.DB.LogEntries(t.Context(), store.LogFilter{Levels: allLevels, Subject: "seerr", Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	household := false
	for _, e := range entries {
		household = household || e.Kind == "integration_secret" && strings.Contains(mustJSON(t, e.Facts), "household sign-in")
	}
	if !household {
		t.Error("no set or clear in the log says household sign-in")
	}
	w.leaks(t, typedKey)
}

// What refuses a key, and what Admin is told about it.
func TestAKeyIsRefused(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		opts   []apitest.Option
		method string
		path   string
		status int
		// because is what Admin is told before: why it cannot be typed.
		because string
	}{
		{"an unknown integration", nil, http.MethodPut, "/api/v1/integrations/nothing/secrets/API_KEY", http.StatusNotFound, ""},
		{"a name it does not declare", nil, http.MethodPut, "/api/v1/integrations/seerr/secrets/TOKEN", http.StatusNotFound, ""},
		{"clearing a name it does not declare", nil, http.MethodDelete, "/api/v1/integrations/seerr/secrets/TOKEN", http.StatusNotFound, ""},
		{"a name that is not a name", nil, http.MethodPut, "/api/v1/integrations/seerr/secrets/api_key", http.StatusUnprocessableEntity, ""},
		{"no seal key", []apitest.Option{apitest.WithSealKey("")}, http.MethodPut, seerrSecret, http.StatusConflict, kit.CannotTypeNoSealKey},
		{
			"set in the environment",
			[]apitest.Option{apitest.WithSecrets(map[string]map[string]string{"seerr": {"API_KEY": "env-key"}})},
			http.MethodPut, seerrSecret, http.StatusConflict, kit.CannotTypeEnvironment,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSecretsWorld(t, tc.opts...)
			if tc.because != "" {
				_, s := w.secret(t, "seerr", "API_KEY")
				if s.CanType || s.CannotTypeBecause != tc.because {
					t.Fatalf("before: %+v", s)
				}
			}
			var body any
			if tc.method == http.MethodPut {
				body = wire.IntegrationSecretInput{Value: typedKey}
			}
			status, answer := w.do(t, withPIN(w.alex, alexPIN), tc.method, tc.path, body)
			if status != tc.status {
				t.Fatalf("%d %s, want %d", status, answer, tc.status)
			}
			if rows, err := w.DB.IntegrationSecrets(t.Context(), ""); err != nil || len(rows) != 0 {
				t.Fatalf("kept: %+v, %v", rows, err)
			}
			w.leaks(t, typedKey)
		})
	}
}

// The environment wins over a typed key, which is then left unused.
func TestTheEnvironmentWins(t *testing.T) {
	t.Parallel()
	seerr, lastKey := fakeSeerr(t)
	w := newSecretsWorld(t, apitest.WithSecrets(map[string]map[string]string{"seerr": {"API_KEY": "env-key"}}))
	if status, _ := w.do(t, withPIN(w.alex, alexPIN), http.MethodPut, "/api/v1/integrations/seerr",
		wire.IntegrationInput{Settings: map[string]string{"address": seerr.URL}}); status != http.StatusOK {
		t.Fatal("set the address")
	}
	// A typed one left from before the environment had it.
	runtime, err := outside.NewRuntime("test", apitest.SealKey)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := runtime.Seal("typed:seerr:API_KEY", outside.NewSecret(typedKey))
	if err != nil {
		t.Fatal(err)
	}
	if err := w.DB.IntegrationSecretSet(t.Context(), "seerr", "API_KEY", sealed, nil); err != nil {
		t.Fatal(err)
	}
	if _, s := w.secret(t, "seerr", "API_KEY"); s.Source != kit.SecretFromEnvironment || !s.IsSet || s.CanType || s.SetAt != nil {
		t.Fatalf("environment: %+v", s)
	}
	if status, body := w.do(t, w.alex, http.MethodPost, "/api/v1/integrations/seerr/check", nil); status != http.StatusOK {
		t.Fatalf("check: %d %s", status, body)
	}
	if lastKey() != "env-key" {
		t.Fatal("Seerr was not sent the environment's key")
	}
}

// A sealed value opens only in its own row, and only with the seal key it
// was sealed with. Anything else reads as not set, and Admin says to type it
// again.
func TestASealedKeyOpensOnlyWhereItWasKept(t *testing.T) {
	t.Parallel()
	sealedWith := func(t *testing.T, key, whose string) string {
		t.Helper()
		runtime, err := outside.NewRuntime("test", key)
		if err != nil {
			t.Fatal(err)
		}
		sealed, err := runtime.Seal(whose, outside.NewSecret(typedKey))
		if err != nil {
			t.Fatal(err)
		}
		return sealed
	}
	const otherKey = "b3RoZXItc2VhbC1rZXktb3RoZXItc2VhbC1rZXktMTI="
	cases := []struct {
		name, key, secret string
		sealed            func(t *testing.T) string
		opens             bool
	}{
		{"its own row", "seerr", "API_KEY", func(t *testing.T) string {
			return sealedWith(t, apitest.SealKey, "typed:seerr:API_KEY")
		}, true},
		{"copied to another integration", "immich", "API_KEY", func(t *testing.T) string {
			return sealedWith(t, apitest.SealKey, "typed:seerr:API_KEY")
		}, false},
		{"copied to another name", "ynab", "CLIENT_SECRET", func(t *testing.T) string {
			return sealedWith(t, apitest.SealKey, "typed:ynab:CLIENT_ID")
		}, false},
		{"sealed with another seal key", "seerr", "API_KEY", func(t *testing.T) string {
			return sealedWith(t, otherKey, "typed:seerr:API_KEY")
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSecretsWorld(t)
			if err := w.DB.IntegrationSecretSet(t.Context(), tc.key, tc.secret, tc.sealed(t), nil); err != nil {
				t.Fatal(err)
			}
			_, s := w.secret(t, tc.key, tc.secret)
			if s.Source != kit.SecretTyped || s.IsSet != tc.opens || (s.Failure != "") == tc.opens {
				t.Fatalf("%+v", s)
			}
			w.leaks(t, typedKey)
		})
	}
}

// Every declared secret can be typed, OAuth client ids and client secrets
// included, and takes effect at once with no restart: the authorize address
// carries the typed client id, and the code is traded with the typed client
// secret.
func TestTypedOAuthClientKeysConnect(t *testing.T) {
	t.Parallel()
	const (
		clientID     = "typed-client-id-8a1f"
		clientSecret = "typed-client-secret-3e9b7c"
	)
	var (
		mu         sync.Mutex
		tradedWith string
	)
	ynab := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			rw.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		tradedWith = r.PostForm.Get("client_id") + " " + r.PostForm.Get("client_secret")
		mu.Unlock()
		rw.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(rw, `{"access_token":"a","refresh_token":"r","expires_in":7200,"token_type":"Bearer"}`)
	}))
	t.Cleanup(ynab.Close)
	w := newSecretsWorld(t, apitest.WithOutside("https://app.ynab.com", ynab.URL))

	if i, _ := w.secret(t, "ynab", "CLIENT_ID"); i.State != kit.IntegrationNeedsSetup {
		t.Fatalf("before: %s", i.State)
	}
	for name, value := range map[string]string{"CLIENT_ID": clientID, "CLIENT_SECRET": clientSecret} {
		status, body := w.do(t, w.householdParent, http.MethodPut, "/api/v1/integrations/ynab/secrets/"+name,
			wire.IntegrationSecretInput{Value: value})
		if status != http.StatusOK {
			t.Fatalf("type %s: %d %s", name, status, body)
		}
	}
	if i, _ := w.secret(t, "ynab", "CLIENT_SECRET"); i.State != kit.IntegrationNeedsConnecting {
		t.Fatalf("typed: %s", i.State)
	}
	status, body := w.do(t, w.alex, http.MethodPost, "/api/v1/integrations/ynab/authorize", struct{}{})
	if status != http.StatusOK || !strings.Contains(body, "client_id="+clientID) {
		t.Fatalf("authorize: %d %s", status, body)
	}
	if back := apitest.Authorize(t, w.alex, "ynab", "the-code"); !strings.Contains(back, "connect=done&integration=ynab") {
		t.Fatalf("callback went to %s", back)
	}
	mu.Lock()
	defer mu.Unlock()
	if tradedWith != clientID+" "+clientSecret {
		t.Fatalf("the code was traded with %q", tradedWith)
	}
	// A client secret is never in an answer, a log line or a record. The
	// client id is public: it is in the authorize address by design.
	w.leaks(t, clientSecret)
}

// envOnly declares a system whose one secret only the environment may hold.
type envOnly struct{}

func (envOnly) Integrations() []home.Integration {
	return []home.Integration{{
		Key: "beacon", Name: "Beacon", Detail: "A system with a key nobody types.",
		Secrets: []home.Secret{{Name: "KEY", Label: "Key", Help: "Set by whoever runs the server.", EnvOnly: true}},
	}}
}

func withEnvOnly() apitest.Option {
	return apitest.WithModules(func(home.Deps) []modules.Module {
		return []modules.Module{{
			ID: "beacon", Name: "Beacon", About: "A module with a key nobody types.",
			Services: []any{envOnly{}},
		}}
	})
}

// A key only the environment may hold is refused from a parent before it is
// sealed or written, and the refusal does not repeat it.
func TestAnEnvironmentOnlyKeyIsNeverTyped(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, path string
		body       any
	}{
		{"by its own route", "/api/v1/integrations/beacon/secrets/KEY", wire.IntegrationSecretInput{Value: typedKey}},
		{"with the settings", "/api/v1/integrations/beacon", wire.IntegrationInput{
			Settings: map[string]string{}, Secrets: map[string]string{"KEY": typedKey},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSecretsWorld(t, withEnvOnly())
			status, answer := w.do(t, withPIN(w.alex, alexPIN), http.MethodPut, tc.path, tc.body)
			if status != http.StatusConflict || !strings.Contains(answer, "only be set in the environment") {
				t.Errorf("typing it answered %d %s", status, answer)
			}
			rows, err := w.DB.IntegrationSecrets(t.Context(), "")
			if err != nil || len(rows) != 0 {
				t.Errorf("kept %d rows, %v", len(rows), err)
			}
			system, s := w.secret(t, "beacon", "KEY")
			if system.CanTypeSecrets || s.CanType || s.CannotTypeBecause != kit.CannotTypeEnvironmentOnly {
				t.Errorf("Admin is told %+v of a system that %+v", s, system)
			}
			w.leaks(t, typedKey)
		})
	}
}

// A sealed row for such a key, however it got there, is not read: only the
// environment's value counts.
func TestAnEnvironmentOnlyKeyIgnoresASealedRow(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		env    map[string]map[string]string
		source string
	}{
		{"nothing in the environment", nil, kit.SecretNone},
		{"set in the environment", map[string]map[string]string{"beacon": {"KEY": "from-the-environment"}}, kit.SecretFromEnvironment},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSecretsWorld(t, withEnvOnly(), apitest.WithSecrets(tc.env))
			runtime, err := outside.NewRuntime("test", apitest.SealKey)
			if err != nil {
				t.Fatal(err)
			}
			sealed, err := runtime.Seal("typed:beacon:KEY", outside.NewSecret(typedKey))
			if err != nil {
				t.Fatal(err)
			}
			if err := w.DB.IntegrationSecretSet(t.Context(), "beacon", "KEY", sealed, nil); err != nil {
				t.Fatal(err)
			}
			_, s := w.secret(t, "beacon", "KEY")
			if s.IsSet != (tc.source == kit.SecretFromEnvironment) || s.Source != tc.source {
				t.Errorf("Admin is told %+v, want source %q", s, tc.source)
			}
			w.leaks(t, typedKey)
			w.leaks(t, "from-the-environment")
		})
	}
}
