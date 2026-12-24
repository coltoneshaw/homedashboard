package strava_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/mock/strava"
)

var day = time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC)

func serve(t *testing.T, h http.Handler, method, target string, form url.Values, token string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if form != nil {
		req = httptest.NewRequestWithContext(t.Context(), method, target, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequestWithContext(t.Context(), method, target, http.NoBody)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// signedIn is a stand-in whose account has signed in and traded its code.
func signedIn(t *testing.T, account string) (http.Handler, string) {
	t.Helper()
	h := strava.New(func() time.Time { return day })
	const back = "http://app.test/callback"
	q := url.Values{"response_type": {"code"}, "client_id": {strava.ClientID}, "redirect_uri": {back}, "account": {account}, "state": {"s1"}}
	if rec := serve(t, h, http.MethodGet, "/oauth/authorize?"+q.Encode(), nil, ""); rec.Code != http.StatusFound || !strings.Contains(rec.Header().Get("Location"), "state=s1") {
		t.Fatalf("sign-in answered %d to %s", rec.Code, rec.Header().Get("Location"))
	}
	rec := serve(t, h, http.MethodPost, "/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "code": {strava.CodeFor(account)}, "redirect_uri": {back},
		"client_id": {strava.ClientID}, "client_secret": {strava.ClientSecret},
	}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("token answered %d: %s", rec.Code, rec.Body)
	}
	var got struct {
		Access, Refresh string
	}
	var raw map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	got.Access, _ = raw["access_token"].(string)
	got.Refresh, _ = raw["refresh_token"].(string)
	if got.Refresh != strava.RefreshFor(account) {
		t.Fatalf("refresh token %q", got.Refresh)
	}
	return h, got.Access
}

func TestTokenTrade(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		form url.Values
		want int
	}{
		{"a wrong secret", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {strava.RefreshFor("alex")}, "client_id": {strava.ClientID}, "client_secret": {"no"}}, http.StatusUnauthorized},
		{"a refresh token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {strava.RefreshFor("alex")}, "client_id": {strava.ClientID}, "client_secret": {strava.ClientSecret}}, http.StatusOK},
		{"a refresh token nobody has", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {"mock-refresh-eve"}, "client_id": {strava.ClientID}, "client_secret": {strava.ClientSecret}}, http.StatusBadRequest},
		{"a code with no sign-in", url.Values{"grant_type": {"authorization_code"}, "code": {strava.CodeFor("alex")}, "client_id": {strava.ClientID}, "client_secret": {strava.ClientSecret}}, http.StatusBadRequest},
		{"a grant that is not one", url.Values{"grant_type": {"password"}, "client_id": {strava.ClientID}, "client_secret": {strava.ClientSecret}}, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := strava.New(func() time.Time { return day })
			if rec := serve(t, h, http.MethodPost, "/oauth/token", tc.form, ""); rec.Code != tc.want {
				t.Errorf("answered %d, want %d: %s", rec.Code, tc.want, rec.Body)
			}
		})
	}
}

func TestSignInNeedsTheClientAndAnAddress(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		query url.Values
		want  int
	}{
		{"no account asks which", url.Values{"response_type": {"code"}, "client_id": {strava.ClientID}, "redirect_uri": {"http://app.test/cb"}}, http.StatusOK},
		{"another client", url.Values{"response_type": {"code"}, "client_id": {"x"}, "redirect_uri": {"http://app.test/cb"}}, http.StatusBadRequest},
		{"no redirect address", url.Values{"response_type": {"code"}, "client_id": {strava.ClientID}}, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := strava.New(func() time.Time { return day })
			if rec := serve(t, h, http.MethodGet, "/oauth/authorize?"+tc.query.Encode(), nil, ""); rec.Code != tc.want {
				t.Errorf("answered %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestActivitiesAreTheAccountsOwn(t *testing.T) {
	t.Parallel()
	h, token := signedIn(t, "alex")
	after := day.AddDate(0, 0, -90).Unix()
	list := func(query string) []map[string]any {
		t.Helper()
		rec := serve(t, h, http.MethodGet, "/api/v3/athlete/activities?"+query, nil, token)
		if rec.Code != http.StatusOK {
			t.Fatalf("list answered %d: %s", rec.Code, rec.Body)
		}
		var out []map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	if got := len(list("after=" + itoa(after) + "&per_page=100")); got != 5 {
		t.Errorf("Alex has %d activities, want 5", got)
	}
	if got := len(list("after=" + itoa(after) + "&per_page=2&page=3")); got != 1 {
		t.Errorf("the third page of two holds %d, want 1", got)
	}
	if got := len(list("after=" + itoa(day.AddDate(0, 0, -2).Unix()) + "&per_page=100")); got != 2 {
		t.Errorf("since two days ago there are %d, want yesterday's run and that evening's weights", got)
	}
	if rec := serve(t, h, http.MethodGet, "/api/v3/activities/9101", nil, token); rec.Code != http.StatusNotFound {
		t.Errorf("Jo's activity answered %d to Alex", rec.Code)
	}
	if rec := serve(t, h, http.MethodGet, "/api/v3/athlete/activities", nil, "wrong"); rec.Code != http.StatusUnauthorized {
		t.Errorf("a wrong token answered %d", rec.Code)
	}
	rec := serve(t, h, http.MethodGet, "/api/v3/activities/9001", nil, token)
	var one struct {
		Splits []struct {
			Distance   float64 `json:"distance"`
			MovingTime int     `json:"moving_time"`
		} `json:"splits_standard"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &one); err != nil || len(one.Splits) != 4 || one.Splits[0].MovingTime != 900 || one.Splits[3].Distance > 200 {
		t.Errorf("the 3.1 mile run's miles: %v (%v)", one.Splits, err)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
