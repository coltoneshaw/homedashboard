package httpapi

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What Admin is told to set up an integration: testing a connection, the
// OAuth help, the callback's landing and the writes that need a PIN.

// canned is an outside system that answers every call with one status and
// body, and says "ok" with okBody when the status is 200.
type canned struct {
	mu     sync.Mutex
	status int
	body   string
	ok     string
}

func (c *canned) set(status int, body string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.status, c.body = status, body
}

func (c *canned) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.mu.Lock()
	status, body := c.status, c.body
	c.mu.Unlock()
	if r.URL.Path == "/oauth/token" {
		_, _ = io.WriteString(w, `{"access_token":"access-1","refresh_token":"refresh-1","expires_in":7200,"scope":"read-only"}`)
		return
	}
	if status == http.StatusOK {
		body = c.ok
	}
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

func getIntegrations(t *testing.T, w *secretsWorld) []wire.Integration {
	t.Helper()
	status, body := w.do(t, w.alex, http.MethodGet, "/api/v1/integrations", nil)
	if status != http.StatusOK {
		t.Fatalf("list: %d %s", status, body)
	}
	return apitest.Decode[wire.IntegrationList](t, &http.Response{Body: io.NopCloser(strings.NewReader(body))}).Integrations
}

func getIntegration(t *testing.T, w *secretsWorld, key string) wire.Integration {
	t.Helper()
	for _, i := range getIntegrations(t, w) {
		if i.Key == key {
			return i
		}
	}
	t.Fatalf("no integration %s", key)
	return wire.Integration{}
}

const upstreamWords = "leak-me-upstream-words-7731"

func TestTestingAConnectionSaysWhatIsWrong(t *testing.T) {
	t.Parallel()
	forbidden := `{"message":"Missing required permission: asset.read","detail":"` + upstreamWords + `"}`
	systems := []struct {
		name, key, setting, ok string
		secrets                map[string]string
		cases                  []struct {
			name    string
			status  int
			body    string
			state   string
			missing string
		}
	}{
		{"Immich", "immich", "url", `[]`, map[string]string{"API_KEY": "k"}, []struct {
			name    string
			status  int
			body    string
			state   string
			missing string
		}{
			{"answering", 200, "", "connected", ""},
			{"key unknown", 401, upstreamWords, "wrong_key", ""},
			{"permission named", 403, forbidden, "missing_permission", "asset.read"},
			{"permission not named", 403, upstreamWords, "missing_permission", ""},
			{"something that is not a permission name", 403, `{"message":"Missing required permission: Asset.Read; ` + upstreamWords + `"}`, "missing_permission", ""},
			{"down", 500, upstreamWords, "unreachable", ""},
		}},
		{"Seerr", "seerr", "address", `{"id":1}`, map[string]string{"API_KEY": "k"}, []struct {
			name    string
			status  int
			body    string
			state   string
			missing string
		}{
			{"answering", 200, "", "connected", ""},
			{"no key", 401, upstreamWords, "wrong_key", ""},
			{"wrong key", 403, forbidden, "wrong_key", ""},
			{"down", 502, upstreamWords, "unreachable", ""},
		}},
		{"Mealie", "mealie", "address", `{"groupSlug":"home"}`, map[string]string{"API_TOKEN": "k"}, []struct {
			name    string
			status  int
			body    string
			state   string
			missing string
		}{
			{"answering", 200, "", "connected", ""},
			{"wrong token", 401, upstreamWords, "wrong_key", ""},
			{"down", 500, upstreamWords, "unreachable", ""},
		}},
	}
	for _, sys := range systems {
		t.Run(sys.name, func(t *testing.T) {
			t.Parallel()
			fake := &canned{ok: sys.ok, status: 200}
			srv := httptest.NewServer(fake)
			t.Cleanup(srv.Close)
			w := newSecretsWorld(t, apitest.WithSecrets(map[string]map[string]string{sys.key: sys.secrets}))
			path := "/api/v1/integrations/" + sys.key

			// Not set up: nothing is sent.
			status, body := w.do(t, w.alex, http.MethodPost, path+"/test", nil)
			got := apitest.Decode[wire.IntegrationTest](t, &http.Response{Body: io.NopCloser(strings.NewReader(body))})
			if status != http.StatusOK || got.State != "not_set_up" {
				t.Fatalf("before the address: %d %s", status, body)
			}
			if status, body := w.do(t, withPIN(w.alex, alexPIN), http.MethodPut, path,
				wire.IntegrationInput{Settings: map[string]string{sys.setting: srv.URL}}); status != http.StatusOK {
				t.Fatalf("address: %d %s", status, body)
			}
			for _, tc := range sys.cases {
				fake.set(tc.status, tc.body)
				status, body := w.do(t, w.alex, http.MethodPost, path+"/test", nil)
				got := apitest.Decode[wire.IntegrationTest](t, &http.Response{Body: io.NopCloser(strings.NewReader(body))})
				if status != http.StatusOK || got.State != tc.state || got.Missing != tc.missing || got.At.IsZero() {
					t.Errorf("%s: %d %s, want %s %q", tc.name, status, body, tc.state, tc.missing)
				}
				// It is kept and shown with the integration.
				kept := getIntegration(t, w, sys.key)
				wantKind := tc.state
				if tc.state == "connected" {
					wantKind = ""
				}
				if kept.FailureKind != wantKind || kept.FailureMissing != tc.missing || kept.CheckedAt == nil {
					t.Errorf("%s: kept kind %q missing %q", tc.name, kept.FailureKind, kept.FailureMissing)
				}
				if tc.state != "connected" && kept.Failure == "" {
					t.Errorf("%s: no sentence kept", tc.name)
				}
			}
			// Nothing of what the system said, but a permission's name, got out.
			w.leaks(t, upstreamWords)
		})
	}
}

func TestTestingAnOAuthConnection(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		status  int
		state   string
		failure string
	}{
		{"answering", 200, "connected", ""},
		{"refused", 401, "wrong_key", "It needs connecting again."},
		{"down", 503, "unreachable", "It did not answer."},
	}
	fake := &canned{ok: `{"data":{"user":{"id":"u"}}}`, status: 200}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	w := newSecretsWorld(t,
		apitest.WithOutside("https://api.ynab.com", srv.URL), apitest.WithOutside("https://app.ynab.com", srv.URL),
		apitest.WithSecrets(map[string]map[string]string{"ynab": {"CLIENT_ID": "id", "CLIENT_SECRET": "secret"}}))

	// Nobody has connected: nothing to ask.
	status, body := w.do(t, w.alex, http.MethodPost, "/api/v1/integrations/ynab/test", nil)
	if got := apitest.Decode[wire.IntegrationTest](t, &http.Response{Body: io.NopCloser(strings.NewReader(body))}); status != http.StatusOK || got.State != "not_set_up" {
		t.Fatalf("before connecting: %d %s", status, body)
	}
	runtime, err := outside.NewRuntime("test", apitest.SealKey)
	if err != nil {
		t.Fatal(err)
	}
	alex := w.Person(t, "Alex")
	sealed, err := runtime.Seal(fmt.Sprintf("ynab:%d", alex.ID), outside.NewSecret("refresh-1"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.DB.IntegrationAccountSave(t.Context(), "ynab", alex.ID, sealed, "read-only", true); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		fake.set(tc.status, "")
		status, body := w.do(t, w.alex, http.MethodPost, "/api/v1/integrations/ynab/test", nil)
		got := apitest.Decode[wire.IntegrationTest](t, &http.Response{Body: io.NopCloser(strings.NewReader(body))})
		if status != http.StatusOK || got.State != tc.state {
			t.Errorf("%s: %d %s, want %s", tc.name, status, body, tc.state)
		}
		if kept := getIntegration(t, w, "ynab"); kept.Failure != tc.failure {
			t.Errorf("%s: the sentence is %q, want %q", tc.name, kept.Failure, tc.failure)
		}
	}
}

func TestTestingIsForParentsOnly(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	kid := w.Person(t, "Fi")
	for name, client := range map[string]*apitest.Client{"a kid": w.AsPerson(t, kid.ID), "a bare screen": w.AsDevice(t)} {
		if status, body := w.do(t, client, http.MethodPost, "/api/v1/integrations/seerr/test", nil); status != http.StatusForbidden {
			t.Errorf("%s: %d %s", name, status, body)
		}
	}
	// A parent needs no PIN for it.
	if status, body := w.do(t, w.alex, http.MethodPost, "/api/v1/integrations/seerr/test", nil); status != http.StatusOK {
		t.Errorf("a parent: %d %s", status, body)
	}
	if status, _ := w.do(t, w.alex, http.MethodPost, "/api/v1/integrations/nothing/test", nil); status != http.StatusNotFound {
		t.Errorf("unknown: %d", status)
	}
}

func TestTheOAuthHelpSaysWhatToDo(t *testing.T) {
	t.Parallel()
	ynabSecrets := apitest.WithSecrets(map[string]map[string]string{"ynab": {"CLIENT_ID": "id", "CLIENT_SECRET": "s"}})
	google := apitest.WithSecrets(map[string]map[string]string{"google_calendar": {"CLIENT_ID": "id", "CLIENT_SECRET": "s"}})
	cases := []struct {
		name    string
		key     string
		opts    []apitest.Option
		can     bool
		because string
	}{
		// YNAB takes only https or this machine, and the test server's
		// address is plain http: that is said first. The rows that need a
		// ready system are in kit's OAuthHelp test, with https.
		{"ynab on http, no client", "ynab", nil, false, "public_url_not_https"},
		{"ynab on http, ready otherwise", "ynab", []apitest.Option{ynabSecrets}, false, "public_url_not_https"},
		{"a system that wants https, on http", "google_calendar", []apitest.Option{google}, false, "public_url_not_https"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSecretsWorld(t, tc.opts...)
			got := getIntegration(t, w, tc.key)
			if got.OAuth == nil || got.OAuth.CanConnect != tc.can || got.OAuth.CannotConnectBecause != tc.because {
				t.Fatalf("%+v", got.OAuth)
			}
			// Given even when connecting cannot work yet: to register first.
			if want := apitest.PublicURL + "/api/v1/integrations/" + tc.key + "/authorize/callback"; got.OAuth.RedirectURL != want {
				t.Fatalf("redirect %q, want %q", got.OAuth.RedirectURL, want)
			}
		})
	}
	t.Run("a system with no OAuth has none", func(t *testing.T) {
		t.Parallel()
		if got := getIntegration(t, newSecretsWorld(t), "seerr"); got.OAuth != nil {
			t.Fatalf("%+v", got.OAuth)
		}
	})
	t.Run("the redirect is what authorize sends", func(t *testing.T) {
		t.Parallel()
		w := newSecretsWorld(t, ynabSecrets)
		status, body := w.do(t, w.alex, http.MethodPost, "/api/v1/integrations/ynab/authorize", struct{}{})
		if status != http.StatusOK {
			t.Fatalf("%d %s", status, body)
		}
		sent := apitest.Decode[wire.IntegrationAuthorize](t, &http.Response{Body: io.NopCloser(strings.NewReader(body))})
		parsed, err := url.Parse(sent.URL)
		if err != nil {
			t.Fatal(err)
		}
		if got := getIntegration(t, w, "ynab").OAuth.RedirectURL; got == "" || parsed.Query().Get("redirect_uri") != got {
			t.Fatalf("authorize sent %q, Admin shows %q", parsed.Query().Get("redirect_uri"), got)
		}
	})
}

func TestTheCallbackAlwaysLandsOnAdmin(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	cases := []struct {
		name, key, query, want string
	}{
		{"the parent said no", "ynab", "error=access_denied&state=x", "connect=denied&integration=ynab"},
		{"the system errs", "ynab", "error=server_error&state=x", "connect=failed&integration=ynab"},
		{"the system's words stay out", "ynab", "error=" + url.QueryEscape("<script>alert(1)</script>"), "connect=failed&integration=ynab"},
		{"a state nobody was sent with", "ynab", "state=made-up&code=c", "connect=expired&integration=ynab"},
		{"no code", "ynab", "state=made-up", "connect=failed&integration=ynab"},
		{"nothing", "ynab", "", "connect=failed&integration=ynab"},
		{"a state far too long", "ynab", "state=" + strings.Repeat("x", 500) + "&code=c", "connect=failed&integration=ynab"},
		{"an integration nobody declares", "nothing", "state=x&code=c", "connect=failed&integration=nothing"},
		{"a system that is not OAuth", "seerr", "state=x&code=c", "connect=failed&integration=seerr"},
	}
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet,
				w.URL+"/api/v1/integrations/"+tc.key+"/authorize/callback?"+tc.query, http.NoBody)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := noFollow.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			if want := apitest.PublicURL + "/admin/integrations?" + tc.want; resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != want {
				t.Fatalf("%d to %q, want %q", resp.StatusCode, resp.Header.Get("Location"), want)
			}
		})
	}
}

func TestATypedKeyWithAControlCharacterIsRefused(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	pinned := withPIN(w.alex, alexPIN)
	for name, value := range map[string]string{
		"a line break": typedKey + "\nmore", "a tab": typedKey + "\t", "a null": typedKey + "\x00", "delete": typedKey + "\x7f",
		"a right-to-left override": typedKey + "\u202e", "a zero-width space": typedKey + "\u200b",
		"a byte order mark": "\ufeff" + typedKey, "a word joiner": typedKey + "\u2060",
	} {
		status, body := w.do(t, pinned, http.MethodPut, seerrSecret, wire.IntegrationSecretInput{Value: value})
		if status != http.StatusUnprocessableEntity || strings.Contains(body, typedKey) {
			t.Errorf("%s: %d %s", name, status, body)
		}
	}
	if rows, err := w.DB.IntegrationSecrets(t.Context(), ""); err != nil || len(rows) != 0 {
		t.Fatalf("kept: %+v, %v", rows, err)
	}
	w.leaks(t, typedKey)
}

func TestATypedKeyCanBeClearedOnceTheEnvironmentHasIt(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t, apitest.WithSecrets(map[string]map[string]string{"seerr": {"API_KEY": "env-key"}}))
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
	if status, body := w.do(t, withPIN(w.alex, alexPIN), http.MethodDelete, seerrSecret, nil); status != http.StatusNoContent {
		t.Fatalf("clear: %d %s", status, body)
	}
	if rows, err := w.DB.IntegrationSecrets(t.Context(), ""); err != nil || len(rows) != 0 {
		t.Fatalf("the typed row is still there: %+v, %v", rows, err)
	}
	if _, s := w.secret(t, "seerr", "API_KEY"); s.Source != kit.SecretFromEnvironment || !s.IsSet {
		t.Fatalf("the environment's key is gone: %+v", s)
	}
}

// A change to the field that says where the secrets go needs the PIN, as
// typing a key does. Mealie has such a field and one that is not.
func TestChangingAnAddressNeedsAParentsPIN(t *testing.T) {
	t.Parallel()
	const path = "/api/v1/integrations/mealie"
	cases := []struct {
		name         string
		client       func(t *testing.T, w *secretsWorld) *apitest.Client
		settings     map[string]string
		status       int
		parentNeeded bool
	}{
		{
			"an address change at a bare screen, no PIN", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.AsDevice(t) },
			map[string]string{"address": "http://elsewhere.example"},
			http.StatusForbidden, true,
		},
		{
			// Their PIN session is the PIN behind it.
			"an address change by a parent signed in by PIN, no PIN on the write",
			func(t *testing.T, w *secretsWorld) *apitest.Client { return w.alex },
			map[string]string{"address": "http://elsewhere.example"},
			http.StatusOK, false,
		},
		{
			"an address change with a wrong PIN", func(t *testing.T, w *secretsWorld) *apitest.Client { return withPIN(w.alex, wrongPIN) },
			map[string]string{"address": "http://elsewhere.example"},
			http.StatusUnauthorized, false,
		},
		{
			"an address change with the PIN", func(t *testing.T, w *secretsWorld) *apitest.Client { return withPIN(w.alex, alexPIN) },
			map[string]string{"address": "http://elsewhere.example"},
			http.StatusOK, false,
		},
		{
			"an address change by a household sign-in parent", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.householdParent },
			map[string]string{"address": "http://elsewhere.example"},
			http.StatusOK, false,
		},
		{
			"another field only", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.alex },
			map[string]string{"address": "http://mealie.example", "publicUrl": "https://food.example"},
			http.StatusOK, false,
		},
		{
			"a kid at a screen", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.AsPerson(t, w.Person(t, "Fi").ID) },
			map[string]string{"address": "http://elsewhere.example"},
			http.StatusForbidden, true,
		},
		{
			"a service token", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.AsService(t, auth.ScopeAdmin) },
			map[string]string{"address": "http://elsewhere.example"},
			http.StatusForbidden, false,
		},
		{
			// Leaving the address out is a request to have none, which is a
			// change: it needs the PIN, and with it the address is cleared.
			"the address left out, no PIN", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.AsDevice(t) },
			map[string]string{"publicUrl": "https://food.example"},
			http.StatusForbidden, true,
		},
		{
			"the address left out, with the PIN", func(t *testing.T, w *secretsWorld) *apitest.Client { return withPIN(w.alex, alexPIN) },
			map[string]string{"publicUrl": "https://food.example"},
			http.StatusOK, false,
		},
		{
			"the same address again", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.alex },
			map[string]string{"address": "http://mealie.example"},
			http.StatusOK, false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSecretsWorld(t)
			// The address that is kept, set by a parent who had the PIN.
			if status, body := w.do(t, withPIN(w.alex, alexPIN), http.MethodPut, path,
				wire.IntegrationInput{Settings: map[string]string{"address": "http://mealie.example"}}); status != http.StatusOK {
				t.Fatalf("first address: %d %s", status, body)
			}
			status, body := w.do(t, tc.client(t, w), http.MethodPut, path, wire.IntegrationInput{Settings: tc.settings})
			if status != tc.status {
				t.Fatalf("%d %s, want %d", status, body, tc.status)
			}
			if got := strings.Contains(body, `"type":"`+kit.ParentNeeded+`"`); got != tc.parentNeeded {
				t.Fatalf("parent_needed %v, want %v: %s", got, tc.parentNeeded, body)
			}
			// A refused change changed nothing.
			address := ""
			for _, f := range getIntegration(t, w, "mealie").Fields {
				if f.Key == "address" {
					address = f.Value
				}
			}
			want := tc.settings["address"]
			if tc.status != http.StatusOK {
				want = "http://mealie.example"
			}
			if address != want {
				t.Fatalf("the address is now %q, want %q", address, want)
			}
		})
	}
}

// A value a route refuses is never sent back, written to the log or put in
// a header: not for a value too long, one with a control character, a body
// that is not JSON, or a value of the wrong type. The marker is made up.
func TestARefusedValueIsNeverEchoed(t *testing.T) {
	t.Parallel()
	const marker = "marker-9f3c1a77e2b4-not-a-real-key"
	cases := []struct {
		name, body string
	}{
		{"too long", `{"value":"` + marker + strings.Repeat("x", 4200) + `"}`},
		{"a control character", `{"value":"` + marker + `\u0007\nmore"}`},
		{"not JSON", `{"value":"` + marker + `", oops`},
		{"not JSON at all", marker},
		{"the wrong type", `{"value":["` + marker + `"]}`},
		{"a number for a string", `{"value":12345,"extra":"` + marker + `"}`},
		// Only a property's name is shown by the validator (in "location"); a
		// value never is. A key is a value, never a name.
		{"an unknown field", `{"value":"fine","extra":"` + marker + `"}`},
		{"empty", `{"value":"","note":"` + marker + `"}`},
		// The settings route's own body, with the marker as a settings name
		// and as a value. Neither is sent back, logged or kept.
		{"a settings name", `{"settings":{"` + marker + `":"x"}}`},
		{"a value of an unknown setting", `{"settings":{"nothing":"` + marker + `"}}`},
		{"a value too long", `{"settings":{"address":"` + marker + strings.Repeat("x", 600) + `"}}`},
		{"a name and a value together", `{"settings":{"` + marker + `":"` + marker + `"}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSecretsWorld(t)
			client := withPIN(w.alex, alexPIN)
			for _, path := range []string{seerrSecret, "/api/v1/integrations/seerr"} {
				req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, w.URL+path, strings.NewReader(tc.body))
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Content-Type", "application/json")
				client.Sign(req)
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				raw, _ := io.ReadAll(resp.Body)
				_ = resp.Body.Close()
				if resp.StatusCode < 400 && tc.name != "an unknown field" && tc.name != "empty" {
					t.Errorf("%s %s: %d %s", tc.name, path, resp.StatusCode, raw)
				}
				if strings.Contains(string(raw), marker) {
					t.Errorf("%s %s: the body echoes it: %s", tc.name, path, raw)
				}
				for name, values := range resp.Header {
					if strings.Contains(strings.Join(values, ","), marker) {
						t.Errorf("%s %s: header %s carries it", tc.name, path, name)
					}
				}
			}
			if strings.Contains(w.logs.String(), marker) {
				t.Errorf("%s: it is in the log", tc.name)
			}
			w.leaks(t, marker)
		})
	}
}
