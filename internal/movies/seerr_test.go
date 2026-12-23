package movies_test

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/movies"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func seerrEnv(t *testing.T, address, key string, opts ...apitest.Option) *apitest.Env {
	t.Helper()
	if key != "" {
		opts = append(opts, apitest.WithSecrets(map[string]map[string]string{movies.SeerrKey: {"API_KEY": key}}))
	}
	env := moduletest.New(t, opts...)
	if address != "" {
		set := apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+movies.SeerrKey,
			wire.IntegrationInput{Settings: map[string]string{"address": address}})
		apitest.WantStatus(t, set, http.StatusOK)
	}
	return env
}

func seerrState(t *testing.T, env *apitest.Env) wire.Integration {
	t.Helper()
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, i := range apitest.Decode[wire.IntegrationList](t, resp).Integrations {
		if i.Key == movies.SeerrKey {
			return i
		}
	}
	t.Fatal("Seerr is not among the integrations")
	return wire.Integration{}
}

func check(t *testing.T, env *apitest.Env, want int) wire.Integration {
	t.Helper()
	resp := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/"+movies.SeerrKey+"/check", nil)
	apitest.WantStatus(t, resp, want)
	return seerrState(t, env)
}

// answering is a server that says status to everything, with a body that
// quotes the key it was sent, as a proxy in front of Seerr might.
func answering(t *testing.T, status int) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, `{"message":"bad key `+r.Header.Get("X-Api-Key")+`"}`)
	}))
	t.Cleanup(server.Close)
	return server
}

// Not set up, a key Seerr turns away, nowhere to reach and a good one,
// through the whole server. What a parent reads is the fixed sentences, and
// the key is in no log, response or notice.
func TestCheckingSeerr(t *testing.T) {
	t.Parallel()
	standIn := httptest.NewServer(seerr.New(nil))
	t.Cleanup(standIn.Close)
	closed := httptest.NewServer(http.NotFoundHandler())
	closedURL := closed.URL
	closed.Close()
	const wrongKey = "a-key-nobody-gave-this-server"

	for _, tc := range []struct {
		name, address, key string
		serve              func(*testing.T) string
		wantStatus         int
		wantState, wantMsg string
	}{
		{name: "no address and no key", wantStatus: http.StatusConflict, wantState: "needs_setup"},
		{name: "a key and no address", key: seerr.APIKey, wantStatus: http.StatusConflict, wantState: "needs_setup"},
		{name: "an address and no key", address: standIn.URL, wantStatus: http.StatusConflict, wantState: "needs_setup"},
		{name: "a wrong key (the stand-in says 403)", address: standIn.URL, key: wrongKey, wantStatus: http.StatusBadGateway, wantState: "failing", wantMsg: "The key was not accepted. Check it, or type it again."},
		{name: "a key answered with 401", serve: func(t *testing.T) string { return answering(t, http.StatusUnauthorized).URL }, key: wrongKey, wantStatus: http.StatusBadGateway, wantState: "failing", wantMsg: "The key was not accepted. Check it, or type it again."},
		{name: "a server error", serve: func(t *testing.T) string { return answering(t, http.StatusInternalServerError).URL }, key: wrongKey, wantStatus: http.StatusBadGateway, wantState: "failing", wantMsg: "It did not answer."},
		{name: "not Seerr", serve: func(t *testing.T) string { return answering(t, http.StatusOK).URL }, key: wrongKey, wantStatus: http.StatusBadGateway, wantState: "failing", wantMsg: "It did not answer."},
		{name: "unreachable", address: closedURL, key: seerr.APIKey, wantStatus: http.StatusBadGateway, wantState: "failing", wantMsg: "It did not answer."},
		{name: "healthy through the stand-in", address: standIn.URL, key: seerr.APIKey, wantStatus: http.StatusOK, wantState: "connected"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			address := tc.address
			if tc.serve != nil {
				address = tc.serve(t)
			}
			var logged apitest.LogBuffer
			log := slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
			env := seerrEnv(t, address, tc.key, apitest.WithLog(log))

			got := check(t, env, tc.wantStatus)
			if got.State != tc.wantState || got.Failure != tc.wantMsg {
				t.Fatalf("state %q, failure %q; want %q, %q", got.State, got.Failure, tc.wantState, tc.wantMsg)
			}
			said := []byte(got.Failure)
			for _, c := range []*apitest.Client{env.AsParent(t), env.AsDevice(t)} {
				for _, path := range []string{"/api/v1/integrations/states", "/api/v1/notices", "/api/v1/logs"} {
					resp := apitest.Do(t, c, http.MethodGet, path, nil)
					b, _ := io.ReadAll(resp.Body)
					_ = resp.Body.Close()
					said = append(said, b...)
				}
			}
			resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)
			b, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			said = append(said, b...)
			said = append(said, logged.Bytes()...)
			for _, secret := range []string{wrongKey, seerr.APIKey} {
				if bytes.Contains(said, []byte(secret)) {
					t.Errorf("the key reached a log line, notice or response")
				}
			}
			if tc.address != "" && tc.wantState == "failing" && strings.Contains(got.Failure, tc.address) {
				t.Errorf("a sentence has the address in it: %q", got.Failure)
			}
		})
	}
}

// The key goes in a header, and a header goes where a redirect leads. A
// redirect to another host is not followed.
func TestSeerrNeverFollowsARedirectToAnotherHost(t *testing.T) {
	t.Parallel()
	elsewhere := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "" {
			t.Error("the key was sent to the other host")
		}
		t.Error("the redirect was followed")
	}))
	t.Cleanup(elsewhere.Close)
	// 127.0.0.1 and localhost are two hosts.
	away := strings.Replace(elsewhere.URL, "127.0.0.1", "localhost", 1)
	redirecting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, away+r.URL.Path, http.StatusFound)
	}))
	t.Cleanup(redirecting.Close)

	env := seerrEnv(t, redirecting.URL, seerr.APIKey)
	if got := check(t, env, http.StatusBadGateway); got.State != "failing" || got.Failure != "It did not answer." {
		t.Fatalf("after a redirect away: %+v", got)
	}
}

// What a parent types must be an http or https address, and nothing else is
// called.
func TestSeerrRefusesAnAddressThatIsNotHTTP(t *testing.T) {
	t.Parallel()
	for _, address := range []string{"file:///etc/passwd", "ftp://seerr.local", "http://user:pass@seerr.local", "seerr.local:5055", "http://seerr.local?x=1"} {
		t.Run(address, func(t *testing.T) {
			t.Parallel()
			env := seerrEnv(t, address, seerr.APIKey)
			got := check(t, env, http.StatusConflict)
			if got.State == "connected" || strings.Contains(got.Failure, address) {
				t.Fatalf("an address of %q: %+v", address, got)
			}
		})
	}
}
