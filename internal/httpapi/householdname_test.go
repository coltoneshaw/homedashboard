package httpapi

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestHouseholdNameReaders: every reader that is let in gets the name on the
// session; a browser nobody has set up gets a body without the key at all.
func TestHouseholdNameReaders(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/settings",
		wire.SettingsInput{HouseholdName: kit.Ptr("The Alder House")}), http.StatusOK)

	tests := []struct {
		name   string
		client func() *apitest.Client
		want   string
	}{
		{"enrolled screen, nobody signed in", func() *apitest.Client { return ts.AsDevice(t) }, "The Alder House"},
		{"a parent", func() *apitest.Client { return parent }, "The Alder House"},
		{"a kid", func() *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Fi").ID) }, "The Alder House"},
		{"service token, read", func() *apitest.Client { return ts.AsService(t, auth.ScopeRead) }, "The Alder House"},
		{"service token, admin", func() *apitest.Client { return ts.AsService(t, auth.ScopeAdmin) }, "The Alder House"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := getSession(t, tt.client()).HouseholdName; got != tt.want {
				t.Fatalf("householdName %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("unenrolled reader learns nothing", func(t *testing.T) {
		t.Parallel()
		resp := apitest.Do(t, ts.Anonymous(), http.MethodGet, "/api/v1/session", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(string(raw)), "alder") || strings.Contains(string(raw), "householdName") {
			t.Fatalf("the unenrolled body names the household: %s", raw)
		}
	})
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
		{"forty characters", strings.Repeat("a", 40), http.StatusOK, strings.Repeat("a", 40)},
		{"forty-one characters", strings.Repeat("a", 41), http.StatusUnprocessableEntity, ""},
		{"only punctuation", " --- ", http.StatusUnprocessableEntity, ""},
		{"only spaces clears", "   ", http.StatusOK, ""},
		{"empty clears", "", http.StatusOK, ""},
	}
	for _, tt := range tests {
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
				t.Errorf("%s: a refused name was stored: %q", tt.name, after.HouseholdName)
			}
			continue
		}
		if got := apitest.Decode[wire.Settings](t, resp).HouseholdName; got != tt.want || after.HouseholdName != tt.want {
			t.Errorf("%s: answered %q, stored %q, want %q", tt.name, got, after.HouseholdName, tt.want)
		}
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
