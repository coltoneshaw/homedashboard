package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestHouseholdNameReaders: every reader that is let in gets the name on the
// session; every reader who is not enrolled gets a body without the key.
func TestHouseholdNameReaders(t *testing.T) {
	t.Parallel()
	ts := startTestServer(t, []apitest.Option{apitest.WithHousehold()})
	parent := ts.AsParent(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/settings",
		wire.SettingsInput{HouseholdName: kit.Ptr("The Alder House")}), http.StatusOK)

	revoked := ts.AsDevice(t)
	if _, err := ts.DB.DeviceRevoke(t.Context(), revoked.DeviceID); err != nil {
		t.Fatal(err)
	}
	unknown := ts.Anonymous()
	unknown.SetCookie(auth.DeviceCookieName, strings.Repeat("x", 43))

	let := []struct {
		name   string
		client func() *apitest.Client
	}{
		{"enrolled screen, nobody signed in", func() *apitest.Client { return ts.AsDevice(t) }},
		{"a parent", func() *apitest.Client { return parent }},
		{"a kid", func() *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Fi").ID) }},
		{"a proxy sign-in", func() *apitest.Client { return ts.AsHouseholdKid(t) }},
		{"service token, read", func() *apitest.Client { return ts.AsService(t, auth.ScopeRead) }},
		{"service token, write", func() *apitest.Client { return ts.AsService(t, auth.ScopeWrite) }},
		{"service token, admin", func() *apitest.Client { return ts.AsService(t, auth.ScopeAdmin) }},
	}
	for _, tt := range let {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := getSession(t, tt.client()).HouseholdName; got != "The Alder House" {
				t.Fatalf("householdName %q", got)
			}
		})
	}

	refused := []struct {
		name   string
		client *apitest.Client
	}{
		{"no credential", ts.Anonymous()},
		{"an unknown device cookie", unknown},
		{"a revoked device whose cookie lives", revoked},
	}
	for _, tt := range refused {
		t.Run("unenrolled: "+tt.name, func(t *testing.T) {
			t.Parallel()
			resp := apitest.Do(t, tt.client, http.MethodGet, "/api/v1/session", nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			raw, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			var body map[string]any
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Fatal(err)
			}
			if _, has := body["householdName"]; has || strings.Contains(strings.ToLower(string(raw)), "alder") {
				t.Fatalf("the body names the household: %s", raw)
			}
		})
	}
}

// TestHouseholdNameWrite: who may write it, how it is cleaned, and that only
// a real change reaches the log.
func TestHouseholdNameWrite(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	put := func(c *apitest.Client, name *string) *http.Response {
		return apitest.Do(t, c, http.MethodPut, "/api/v1/settings", wire.SettingsInput{HouseholdName: name})
	}

	tests := []struct {
		name string
		in   string
		code int
		want string
	}{
		{"plain", "The Alder House", http.StatusOK, "The Alder House"},
		{"outer and inner spaces", "  The   Alder\tHouse \n", http.StatusOK, "The Alder House"},
		{"hidden marks dropped", "Alder\u200b House", http.StatusOK, "Alder House"},
		{"a lone hidden mark between spaces", "Alder \u200b House", http.StatusOK, "Alder House"},
		{"forty characters", strings.Repeat("a", 40), http.StatusOK, strings.Repeat("a", 40)},
		{"forty-one characters", strings.Repeat("a", 41), http.StatusUnprocessableEntity, ""},
		{"only punctuation", " --- ", http.StatusUnprocessableEntity, ""},
		{"only spaces clears", "   ", http.StatusOK, ""},
		{"empty clears", "", http.StatusOK, ""},
	}
	// Each row builds on what the one before stored, so they run in order.
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before, err := ts.DB.SettingsGet(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			resp := put(parent, &tt.in)
			apitest.WantStatus(t, resp, tt.code)
			after, err := ts.DB.SettingsGet(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if tt.code != http.StatusOK {
				if after.HouseholdName != before.HouseholdName {
					t.Errorf("a refused name was stored: %q", after.HouseholdName)
				}
				return
			}
			if got := apitest.Decode[wire.Settings](t, resp).HouseholdName; got != tt.want || after.HouseholdName != tt.want {
				t.Errorf("answered %q, stored %q, want %q", got, after.HouseholdName, tt.want)
			}
		})
	}

	// The log gets one line for a change, and none for a save that changes
	// nothing or is refused.
	lines := func() []string {
		entries, err := ts.DB.LogEntries(t.Context(), store.LogFilter{Kind: "household_name", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, 0, len(entries))
		for _, e := range entries {
			out = append(out, e.Title)
		}
		return out
	}
	put(parent, kit.Ptr("Logged House"))
	n := len(lines())
	if got := lines(); got[0] != "Household name set to Logged House" {
		t.Fatalf("log after a change: %v", got)
	}
	put(parent, kit.Ptr(" Logged  House "))
	put(parent, kit.Ptr("---"))
	if got := lines(); len(got) != n {
		t.Fatalf("a save that changed nothing, and a refusal, wrote to the log: %v", got)
	}
	put(parent, kit.Ptr(""))
	if got := lines(); len(got) != n+1 || got[0] != "Household name cleared" {
		t.Fatalf("log after clearing: %v", got)
	}

	// Left out, the name is kept.
	put(parent, kit.Ptr("Kept"))
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/settings", wire.SettingsInput{IdleSeconds: kit.Ptr(100)}), http.StatusOK)
	if st, _ := ts.DB.SettingsGet(t.Context()); st.HouseholdName != "Kept" {
		t.Fatalf("a save that left the name out changed it: %q", st.HouseholdName)
	}

	// Not a parent: refused, nothing stored.
	for name, c := range map[string]*apitest.Client{
		"the screen alone": ts.AsDevice(t),
		"a kid":            ts.AsPerson(t, ts.Person(t, "Fi").ID),
		"a read token":     ts.AsService(t, auth.ScopeRead),
		"an unenrolled":    ts.Anonymous(),
	} {
		if code := put(c, kit.Ptr("Taken")).StatusCode; code != http.StatusForbidden && code != http.StatusUnauthorized {
			t.Errorf("%s: status %d", name, code)
		}
	}
	if st, _ := ts.DB.SettingsGet(t.Context()); st.HouseholdName != "Kept" {
		t.Fatalf("a reader who is no parent changed the name: %q", st.HouseholdName)
	}
}

// TestHouseholdNameLockedScreen: a locked screen with nobody signed in is not
// a parent, so the change is refused and nothing is stored.
func TestHouseholdNameLockedScreen(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	wall := ts.AsLockedWall(t)
	resp := apitest.Do(t, wall, http.MethodPut, "/api/v1/settings", wire.SettingsInput{HouseholdName: kit.Ptr("Nope")})
	apitest.WantStatus(t, resp, http.StatusForbidden)
	if st, _ := ts.DB.SettingsGet(t.Context()); st.HouseholdName != "" {
		t.Fatalf("a locked screen changed the name: %q", st.HouseholdName)
	}
}
