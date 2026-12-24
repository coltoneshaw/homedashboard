package ynab_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/ynab"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	moneyynab "github.com/coltoneshaw/homedashboard/internal/money/ynab"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A parent connects the budget through the stand-in's own sign-in page, the
// money module reads a year from it, and when the access token runs out the
// refresh token is traded for a new one, once. Nothing here reaches the
// internet, and the id and secret are made up.
func TestConnectSyncAndRefreshAgainstTheStandIn(t *testing.T) {
	t.Parallel()
	var tokens atomic.Int32
	mock := ynab.New(func() time.Time { return apitest.Now })
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			tokens.Add(1)
		}
		mock.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)

	env := moduletest.New(t,
		apitest.WithOutside("https://api.ynab.com", server.URL), apitest.WithOutside("https://app.ynab.com", server.URL),
		apitest.WithSecrets(map[string]map[string]string{moneyynab.Key: {"CLIENT_ID": ynab.ClientID, "CLIENT_SECRET": ynab.ClientSecret}}))
	parent := env.AsParent(t)

	// The parent is sent to the stand-in, not to YNAB, and it sends the
	// browser straight back with a code and the state it was given.
	begun := apitest.Do(t, parent, http.MethodPost, "/api/v1/integrations/ynab/authorize", struct{}{})
	apitest.WantStatus(t, begun, http.StatusOK)
	sent := apitest.Decode[struct {
		URL string `json:"url"`
	}](t, begun).URL
	if !strings.HasPrefix(sent, server.URL+"/oauth/authorize?") {
		t.Fatalf("the parent is sent to %q", sent)
	}
	var cookie string
	for _, set := range begun.Cookies() {
		if set.Name == "hd_oauth" {
			cookie = set.Value
		}
	}
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, sent, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := noFollow.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	back, err := url.Parse(resp.Header.Get("Location"))
	if resp.StatusCode != http.StatusFound || err != nil || back.Query().Get("code") != ynab.Code || back.Query().Get("state") == "" {
		t.Fatalf("the sign-in page answered %d, %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if to := apitest.CallbackFrom(t, env, moneyynab.Key, back.Query().Get("state"), cookie, back.Query().Get("code")); to != apitest.PublicURL+"/admin/integrations?connect=done&integration=ynab" {
		t.Fatalf("sent on to %q", to)
	}

	budget := func() wire.Integration {
		t.Helper()
		resp := apitest.Do(t, parent, http.MethodGet, "/api/v1/integrations", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		for _, i := range apitest.Decode[wire.IntegrationList](t, resp).Integrations {
			if i.Key == moneyynab.Key {
				return i
			}
		}
		t.Fatal("the budget is not among the integrations")
		return wire.Integration{}
	}
	held := func() map[string]string {
		out := map[string]string{}
		for _, h := range budget().Holds {
			out[h.Name] = h.Detail
		}
		return out
	}
	// Connected, and the year was read at once.
	if got := budget(); got.State != "connected" {
		t.Fatalf("after connecting: %+v", got)
	}
	if got := held(); got["Months"] != "12" || got["Accounts"] != "5" || got["Scheduled"] != "3" || got["Transactions"] == "" || got["Transactions"] == "0" {
		t.Fatalf("what the stand-in gave: %v", got)
	}
	if tokens.Load() != 1 {
		t.Fatalf("token calls after connecting: %d", tokens.Load())
	}

	// The access token runs out: the refresh token is traded, once, and the
	// read goes on. The one it replaced is no good any more.
	env.Clock.Advance(3 * time.Hour)
	parent = env.AsParent(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, "/api/v1/integrations/ynab/sync", nil), http.StatusOK)
	if got := budget(); got.State != "connected" || tokens.Load() != 2 {
		t.Fatalf("after a refresh: %+v, token calls %d", got, tokens.Load())
	}
	stale, err := server.Client().PostForm(server.URL+"/oauth/token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {"mock-refresh-1"}})
	if err != nil {
		t.Fatal(err)
	}
	_ = stale.Body.Close()
	if stale.StatusCode != http.StatusBadRequest {
		t.Fatalf("a refresh token used twice answered %d", stale.StatusCode)
	}
}

// Only the made-up id and secret are taken: a real one sent here is refused.
func TestTheStandInRefusesAnyOtherSecret(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(ynab.New(func() time.Time { return apitest.Now }))
	t.Cleanup(server.Close)
	signin, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/oauth/authorize?response_type=code&redirect_uri=http%3A%2F%2Fwall.test%2Fback", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	started, err := noFollow.Do(signin)
	if err != nil {
		t.Fatal(err)
	}
	_ = started.Body.Close()
	for name, secret := range map[string]string{"mock": ynab.ClientSecret, "real": "a-real-secret", "none": ""} {
		resp, err := server.Client().PostForm(server.URL+"/oauth/token", url.Values{
			"grant_type": {"authorization_code"}, "code": {ynab.Code}, "redirect_uri": {"http://wall.test/back"}, "client_id": {ynab.ClientID}, "client_secret": {secret},
		})
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if want := name == "mock"; (resp.StatusCode == http.StatusOK) != want {
			t.Fatalf("%s secret answered %d", name, resp.StatusCode)
		}
	}
}
