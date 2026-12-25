package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestCleanHouseholdName holds the one cleaning function that PUT /settings
// and first-time setup both use.
func TestCleanHouseholdName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, in, want string
		refused        bool
	}{
		{"plain", "The Alder House", "The Alder House", false},
		{"only hidden characters cleans to empty", "\u200b\u200d\u202e", "", false},
		{"hidden characters between spaces", " \u200b \u200b ", "", false},
		{"a lone hidden mark between spaces", "Alder \u200b House", "Alder House", false},
		{"a tab is a space", "Alder\tHouse", "Alder House", false},
		{"only punctuation", "!?-", "", true},
		{"forty-one characters", strings.Repeat("a", 41), "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := cleanHouseholdName(tt.in)
			if (err != nil) != tt.refused || got != tt.want {
				t.Fatalf("got %q, %v; want %q, refused %v", got, err, tt.want, tt.refused)
			}
		})
	}
}

// TestSetupWritesTheHouseholdName: the name rides with the first parent, is
// written in the same step, and a bad one spends nothing.
func TestSetupWritesTheHouseholdName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		in       string
		code     int
		wantName string
		wantStep string
	}{
		{"a name starts at family", "The Alder House", http.StatusCreated, "The Alder House", "family"},
		{"no name starts at household", "", http.StatusCreated, "", "household"},
		{"spaces are no name", "   ", http.StatusCreated, "", "household"},
		{"hidden characters only are no name", "\u200b", http.StatusCreated, "", "household"},
		{"punctuation only", "---", http.StatusUnprocessableEntity, "", "household"},
		{"over forty", strings.Repeat("a", 41), http.StatusUnprocessableEntity, "", "household"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newSetupWorld(t)
			code := w.mustPrint(t)
			in := firstParentInput(code)
			in.HouseholdName = tt.in
			addr := browser(w.testServer, "203.0.113.7")
			apitest.WantStatus(t, finishSetup(t, addr, in), tt.code)
			st, err := w.DB.SettingsGet(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if tt.code == http.StatusCreated && (st.HouseholdName != tt.wantName || st.OnboardingStep != tt.wantStep) {
				t.Fatalf("stored %q at %q, want %q at %q", st.HouseholdName, st.OnboardingStep, tt.wantName, tt.wantStep)
			}
			if tt.code != http.StatusCreated {
				// Nothing was made, and the same code still works: the
				// refusal was no guess and spent nothing.
				if people, _ := w.DB.PeopleList(t.Context(), false); len(people) != 0 || st.HouseholdName != "" {
					t.Fatalf("a refused setup left a mark: %d people, name %q", len(people), st.HouseholdName)
				}
				in.HouseholdName = ""
				apitest.WantStatus(t, finishSetup(t, addr, in), http.StatusCreated)
			}
		})
	}
}

// TestSetupNameBadAnswersFiveTimesStillWorks: a bad name is not a wrong code,
// so five of them from one address leave the address its tries.
func TestSetupNameBadAnswersFiveTimesStillWorks(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	code := w.mustPrint(t)
	addr := browser(w.testServer, "203.0.113.7")
	for range auth.SetupAddressTries + 2 {
		in := firstParentInput(code)
		in.HouseholdName = "---"
		apitest.WantStatus(t, finishSetup(t, addr, in), http.StatusUnprocessableEntity)
	}
	apitest.WantStatus(t, finishSetup(t, addr, firstParentInput(code)), http.StatusCreated)
}

// TestSetupNameIgnoredForAnExistingParent: a screen joining a household never
// renames it and never moves its step.
func TestSetupNameIgnoredForAnExistingParent(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	if _, err := w.Auth.ParentAdd(t.Context(), "Jo", "1357"); err != nil {
		t.Fatal(err)
	}
	before, _ := w.DB.SettingsGet(t.Context())
	in := wire.SetupInput{SetupCode: w.mustPrint(t), PIN: "1357", HouseholdName: "Renamed", DeviceName: "Hall", Kind: "wall"}
	apitest.WantStatus(t, finishSetup(t, browser(w.testServer, "203.0.113.7"), in), http.StatusCreated)
	after, _ := w.DB.SettingsGet(t.Context())
	if after.HouseholdName != before.HouseholdName || after.OnboardingStep != before.OnboardingStep {
		t.Fatalf("a joining screen changed the household: %+v to %+v", before, after)
	}
}

// TestOnboardingStep: who sees the step, who moves it, and that done is final.
func TestOnboardingStep(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	put := func(c *apitest.Client, step string) int {
		return apitest.Do(t, c, http.MethodPut, "/api/v1/settings", wire.SettingsInput{OnboardingStep: kit.Ptr(step)}).StatusCode
	}

	// A wall made by hand starts at household.
	if s := getSession(t, parent); s.OnboardingStep != "household" || !s.OnboardingPending {
		t.Fatalf("new wall: %+v", s)
	}

	// Among the first three, either way, and to the same step.
	for _, step := range []string{"family", "screen", "family", "household", "household", "screen"} {
		if code := put(parent, step); code != http.StatusOK {
			t.Fatalf("move to %s: %d", step, code)
		}
		if s := getSession(t, parent); s.OnboardingStep != step || !s.OnboardingPending {
			t.Fatalf("after %s: %+v", step, s)
		}
	}

	// Only a parent sees it, and only a parent moves it.
	for name, c := range map[string]*apitest.Client{
		"the screen alone": ts.AsDevice(t),
		"a kid":            ts.AsPerson(t, ts.Person(t, "Fi").ID),
		"a read token":     ts.AsService(t, auth.ScopeRead),
	} {
		if s := getSession(t, c); s.OnboardingStep != "" || s.OnboardingPending {
			t.Errorf("%s was told the step: %+v", name, s)
		}
		if code := put(c, "done"); code != http.StatusForbidden {
			t.Errorf("%s: moving the step answered %d", name, code)
		}
	}
	if s := getSession(t, ts.AsService(t, auth.ScopeAdmin)); s.OnboardingStep != "screen" {
		t.Errorf("an admin token: %+v", s)
	}
	raw := apitest.Do(t, ts.Anonymous(), http.MethodGet, "/api/v1/session", nil)
	if s := apitest.Decode[wire.Session](t, raw); s.OnboardingStep != "" || s.OnboardingPending {
		t.Errorf("an unenrolled reader was told the step: %+v", s)
	}

	// A step that is not one is refused; done is final.
	if code := put(parent, "later"); code != http.StatusUnprocessableEntity {
		t.Errorf("an unknown step: %d", code)
	}
	if code := put(parent, "done"); code != http.StatusOK {
		t.Fatalf("done: %d", code)
	}
	if s := getSession(t, parent); s.OnboardingStep != "done" || s.OnboardingPending {
		t.Fatalf("done: %+v", s)
	}
	for _, step := range []string{"household", "family", "screen"} {
		if code := put(parent, step); code != http.StatusConflict {
			t.Errorf("from done to %s: %d, want 409", step, code)
		}
	}
	if code := put(parent, "done"); code != http.StatusOK {
		t.Errorf("done again: %d", code)
	}
	if st, _ := ts.DB.SettingsGet(t.Context()); st.OnboardingStep != store.OnboardingDone {
		t.Fatalf("stored %q", st.OnboardingStep)
	}
}

// TestHouseholdNameRefusalsCarryWhatAScreenBranchesOn: the 422s name the field
// and the 409 has its own type, so a screen never reads the sentence.
func TestHouseholdNameRefusalsCarryWhatAScreenBranchesOn(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	read := func(resp *http.Response, status int) map[string]any {
		t.Helper()
		apitest.WantStatus(t, resp, status)
		var body map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		return body
	}
	bad := read(apitest.Do(t, parent, http.MethodPut, "/api/v1/settings",
		wire.SettingsInput{HouseholdName: kit.Ptr("---")}), http.StatusUnprocessableEntity)
	errs, _ := bad["errors"].([]any)
	if len(errs) != 1 {
		t.Fatalf("422 body: %v", bad)
	}
	if first, _ := errs[0].(map[string]any); first["location"] != "body.householdName" || first["message"] != bad["detail"] {
		t.Fatalf("422 error: %v", errs[0])
	}

	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/settings",
		wire.SettingsInput{OnboardingStep: kit.Ptr("done")}), http.StatusOK)
	done := read(apitest.Do(t, parent, http.MethodPut, "/api/v1/settings",
		wire.SettingsInput{OnboardingStep: kit.Ptr("family")}), http.StatusConflict)
	if done["type"] != "onboarding_done" || done["detail"] != "Setup is finished and stays finished." {
		t.Fatalf("409 body: %v", done)
	}

	// The setup route names the same field.
	w := newSetupWorld(t)
	in := firstParentInput(w.mustPrint(t))
	in.HouseholdName = strings.Repeat("a", 41)
	got := read(finishSetup(t, browser(w.testServer, "203.0.113.7"), in), http.StatusUnprocessableEntity)
	if errs, _ := got["errors"].([]any); len(errs) != 1 || errs[0].(map[string]any)["location"] != "body.householdName" {
		t.Fatalf("setup 422 body: %v", got)
	}
}
