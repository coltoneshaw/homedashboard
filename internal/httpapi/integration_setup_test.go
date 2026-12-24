package httpapi

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Admin's Set up form: the address and the keys in one write, one PIN.

const (
	seerrPath  = "/api/v1/integrations/seerr"
	oldAddress = "http://seerr-old.example"
	newAddress = "http://seerr-new.example"
)

// keptAddress is the address a parent set, read as Admin reads it.
func keptAddress(t *testing.T, w *secretsWorld, key string) string {
	t.Helper()
	for _, f := range getIntegration(t, w, key).Fields {
		if f.Key == "address" {
			return f.Value
		}
	}
	return ""
}

// typedNames are the secrets kept for an integration.
func typedNames(t *testing.T, w *secretsWorld, key string) []string {
	t.Helper()
	rows, err := w.DB.IntegrationSecrets(t.Context(), key)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(rows))
	for _, r := range rows {
		names = append(names, r.Name)
	}
	return names
}

func TestSettingsAndAKeyAreKeptTogetherWithOnePIN(t *testing.T) {
	t.Parallel()
	body := wire.IntegrationInput{
		Settings: map[string]string{"address": newAddress},
		Secrets:  map[string]string{"API_KEY": typedKey},
	}
	cases := []struct {
		name         string
		client       func(t *testing.T, w *secretsWorld) *apitest.Client
		status       int
		parentNeeded bool
		kept         bool
	}{
		{"a parent at an enrolled screen with the PIN", func(t *testing.T, w *secretsWorld) *apitest.Client { return withPIN(w.alex, alexPIN) }, http.StatusOK, false, true},
		{"a parent signed in by PIN, none on the write", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.alex }, http.StatusOK, false, true},
		{"a bare screen without the PIN", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.AsDevice(t) }, http.StatusForbidden, true, false},
		{"with a wrong PIN", func(t *testing.T, w *secretsWorld) *apitest.Client { return withPIN(w.alex, wrongPIN) }, http.StatusUnauthorized, false, false},
		{"a parent signed in through the household", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.householdParent }, http.StatusOK, false, true},
		{"a kid at a screen", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.AsPerson(t, w.Person(t, "Fi").ID) }, http.StatusForbidden, true, false},
		{"a bare screen", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.AsDevice(t) }, http.StatusForbidden, true, false},
		{"a bare screen with a parent's PIN", func(t *testing.T, w *secretsWorld) *apitest.Client { return withPIN(w.AsDevice(t), alexPIN) }, http.StatusOK, false, true},
		{"a service token", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.AsService(t, auth.ScopeAdmin) }, http.StatusForbidden, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSecretsWorld(t)
			status, answer := w.do(t, tc.client(t, w), http.MethodPut, seerrPath, body)
			if status != tc.status {
				t.Fatalf("%d %s, want %d", status, answer, tc.status)
			}
			if got := strings.Contains(answer, `"type":"`+kit.ParentNeeded+`"`); got != tc.parentNeeded {
				t.Fatalf("parent_needed %v, want %v: %s", got, tc.parentNeeded, answer)
			}
			wantAddress, wantNames := "", 0
			if tc.kept {
				wantAddress, wantNames = newAddress, 1
			}
			if got := keptAddress(t, w, "seerr"); got != wantAddress {
				t.Errorf("address %q, want %q", got, wantAddress)
			}
			if got := typedNames(t, w, "seerr"); len(got) != wantNames {
				t.Errorf("kept keys %v", got)
			}
			if tc.kept {
				got := apitest.Decode[wire.Integration](t, &http.Response{Body: io.NopCloser(strings.NewReader(answer))})
				var set wire.IntegrationSecret
				for _, s := range got.Secrets {
					if s.Name == "API_KEY" {
						set = s
					}
				}
				if !set.IsSet || set.Source != kit.SecretTyped || set.SetAt == nil || len(got.SecretsCleared) != 0 {
					t.Errorf("the answer: %+v cleared %v", set, got.SecretsCleared)
				}
			}
			w.leaks(t, typedKey)
		})
	}
}

func TestABodyWithNoKeyAndNoAddressChangeNeedsNoPIN(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	if status, body := w.do(t, withPIN(w.alex, alexPIN), http.MethodPut, seerrPath,
		wire.IntegrationInput{Settings: map[string]string{"address": oldAddress}}); status != http.StatusOK {
		t.Fatalf("first: %d %s", status, body)
	}
	for name, body := range map[string]wire.IntegrationInput{
		"no keys":          {Settings: map[string]string{"address": oldAddress}},
		"an empty keys":    {Settings: map[string]string{"address": oldAddress}, Secrets: map[string]string{}},
		"the same address": {Settings: map[string]string{"address": oldAddress}},
	} {
		if status, answer := w.do(t, w.alex, http.MethodPut, seerrPath, body); status != http.StatusOK {
			t.Errorf("%s: %d %s", name, status, answer)
		}
	}
}

func TestAnAddressChangeKeepsOrClearsTheKeys(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		body        wire.IntegrationInput
		wantKept    bool
		wantCleared []string
	}{
		{
			"the key sent again is kept for the new address",
			wire.IntegrationInput{Settings: map[string]string{"address": newAddress}, Secrets: map[string]string{"API_KEY": typedKey + "-new"}},
			true, nil,
		},
		{
			"the key not sent is cleared and named",
			wire.IntegrationInput{Settings: map[string]string{"address": newAddress}},
			false,
			[]string{"API_KEY"},
		},
		{
			"the key not sent while the address stays is untouched",
			wire.IntegrationInput{Settings: map[string]string{"address": oldAddress}},
			true, nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSecretsWorld(t)
			pinned := withPIN(w.alex, alexPIN)
			if status, body := w.do(t, pinned, http.MethodPut, seerrPath, wire.IntegrationInput{
				Settings: map[string]string{"address": oldAddress}, Secrets: map[string]string{"API_KEY": typedKey},
			}); status != http.StatusOK {
				t.Fatalf("first: %d %s", status, body)
			}
			status, answer := w.do(t, pinned, http.MethodPut, seerrPath, tc.body)
			if status != http.StatusOK {
				t.Fatalf("%d %s", status, answer)
			}
			got := apitest.Decode[wire.Integration](t, &http.Response{Body: io.NopCloser(strings.NewReader(answer))})
			if strings.Join(got.SecretsCleared, ",") != strings.Join(tc.wantCleared, ",") {
				t.Errorf("cleared %v, want %v", got.SecretsCleared, tc.wantCleared)
			}
			if kept := len(typedNames(t, w, "seerr")) == 1; kept != tc.wantKept {
				t.Errorf("kept %v, want %v", kept, tc.wantKept)
			}
			w.leaks(t, typedKey)
		})
	}
}

// Nothing is stored unless all of it is.
func TestAllOrNothing(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		opts   []apitest.Option
		body   wire.IntegrationInput
		status int
	}{
		{
			"a refused setting stores no key",
			nil,
			wire.IntegrationInput{Settings: map[string]string{"address": newAddress, "nothing": "x"}, Secrets: map[string]string{"API_KEY": typedKey}},
			http.StatusUnprocessableEntity,
		},
		{
			"a setting too long stores no key",
			nil,
			wire.IntegrationInput{Settings: map[string]string{"address": strings.Repeat("a", 600)}, Secrets: map[string]string{"API_KEY": typedKey}},
			http.StatusUnprocessableEntity,
		},
		{
			"a refused key stores no setting (hidden character)",
			nil,
			wire.IntegrationInput{Settings: map[string]string{"address": newAddress}, Secrets: map[string]string{"API_KEY": typedKey + "\u200b"}},
			http.StatusUnprocessableEntity,
		},
		{
			"a refused key stores no setting (too long)",
			nil,
			wire.IntegrationInput{Settings: map[string]string{"address": newAddress}, Secrets: map[string]string{"API_KEY": strings.Repeat("k", 4097)}},
			http.StatusUnprocessableEntity,
		},
		{
			"a refused key stores no setting (empty)",
			nil,
			wire.IntegrationInput{Settings: map[string]string{"address": newAddress}, Secrets: map[string]string{"API_KEY": ""}},
			http.StatusUnprocessableEntity,
		},
		{
			"a refused key stores no setting (not declared)",
			nil,
			wire.IntegrationInput{Settings: map[string]string{"address": newAddress}, Secrets: map[string]string{"NOT_A_KEY": typedKey}},
			http.StatusUnprocessableEntity,
		},
		{
			"a key the environment holds stores nothing",
			[]apitest.Option{apitest.WithSecrets(map[string]map[string]string{"seerr": {"API_KEY": "env-key"}})},
			wire.IntegrationInput{Settings: map[string]string{"address": newAddress}, Secrets: map[string]string{"API_KEY": typedKey}},
			http.StatusConflict,
		},
		{
			"no seal key stores nothing",
			[]apitest.Option{apitest.WithSealKey("")},
			wire.IntegrationInput{Settings: map[string]string{"address": newAddress}, Secrets: map[string]string{"API_KEY": typedKey}},
			http.StatusConflict,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSecretsWorld(t, tc.opts...)
			pinned := withPIN(w.alex, alexPIN)
			if status, body := w.do(t, pinned, http.MethodPut, seerrPath,
				wire.IntegrationInput{Settings: map[string]string{"address": oldAddress}}); status != http.StatusOK {
				t.Fatalf("first: %d %s", status, body)
			}
			status, answer := w.do(t, pinned, http.MethodPut, seerrPath, tc.body)
			if status != tc.status {
				t.Fatalf("%d %s, want %d", status, answer, tc.status)
			}
			if got := keptAddress(t, w, "seerr"); got != oldAddress {
				t.Errorf("address %q, want it unchanged", got)
			}
			if got := typedNames(t, w, "seerr"); len(got) != 0 {
				t.Errorf("kept keys %v", got)
			}
			w.leaks(t, typedKey)
		})
	}
}

func TestWhatAFormIsToldAboutTypingKeys(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		opts    []apitest.Option
		can     bool
		because string
	}{
		{"with a seal key", nil, true, ""},
		{"without one", []apitest.Option{apitest.WithSealKey("")}, false, "no_seal_key"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSecretsWorld(t, tc.opts...)
			got := getIntegration(t, w, "seerr")
			if got.CanTypeSecrets != tc.can || got.CannotTypeSecretsBecause != tc.because {
				t.Fatalf("%v %q", got.CanTypeSecrets, got.CannotTypeSecretsBecause)
			}
		})
	}
}

// The settings write against a typing of one key and against a clear, sent
// together: no 500, and a key typed before the move never survives it.
func TestTheCombinedWriteRacesAKeyTypedAndAClear(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	pinned := withPIN(w.alex, alexPIN)
	const path = "/api/v1/integrations/mealie"
	others := map[string]sentRequest{
		"a key typed": {http.MethodPut, path + "/secrets/API_TOKEN", wire.IntegrationSecretInput{Value: typedKey + "-solo"}},
		"a clear":     {http.MethodDelete, path + "/secrets/API_TOKEN", nil},
	}
	for name, other := range others {
		for round := range rounds {
			if err := w.DB.IntegrationSet(t.Context(), "mealie", map[string]string{"address": "http://old.example"}); err != nil {
				t.Fatal(err)
			}
			if err := w.DB.IntegrationSecretSet(t.Context(), "mealie", "API_TOKEN", "sealed-before", nil); err != nil {
				t.Fatal(err)
			}
			before := w.Clock.Now()
			w.Clock.Advance(time.Second)
			moved := "http://mealie-" + string(rune('a'+round)) + ".example"
			answers := sendAtOnce(t, w, pinned, []sentRequest{
				other,
				{http.MethodPut, path, wire.IntegrationInput{
					Settings: map[string]string{"address": moved}, Secrets: map[string]string{"API_TOKEN": typedKey},
				}},
			})
			for i, a := range answers {
				if a.status >= http.StatusInternalServerError || a.status >= 300 && a.status != http.StatusNoContent {
					t.Fatalf("%s round %d request %d: %d %s", name, round, i, a.status, a.body)
				}
			}
			rows, err := w.DB.IntegrationSecrets(t.Context(), "mealie")
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range rows {
				if row.Sealed == "sealed-before" || !row.SetAt.After(before) {
					t.Fatalf("%s round %d: a key typed before the move survived: %+v", name, round, row)
				}
			}
		}
	}
	w.leaks(t, typedKey)
}

// The marker is a made-up key. A body the combined write refuses never
// sends it back, logs it, or keeps it.
func TestARefusedKeyInTheSettingsBodyIsNeverEchoed(t *testing.T) {
	t.Parallel()
	const marker = "marker-4d8b2e61c9a0-not-a-real-key"
	cases := []struct {
		name, body string
		env        bool
	}{
		{"too long", `{"settings":{"address":"` + newAddress + `"},"secrets":{"API_KEY":"` + marker + strings.Repeat("x", 4200) + `"}}`, false},
		{"control characters", `{"settings":{"address":"` + newAddress + `"},"secrets":{"API_KEY":"` + marker + `\u0007\nmore"}}`, false},
		{"hidden characters", `{"settings":{"address":"` + newAddress + `"},"secrets":{"API_KEY":"` + marker + `\u202e"}}`, false},
		{"malformed JSON", `{"settings":{"address":"` + newAddress + `"},"secrets":{"API_KEY":"` + marker + `", oops`, false},
		{"not JSON at all", marker, false},
		{"the wrong type", `{"settings":{"address":"` + newAddress + `"},"secrets":{"API_KEY":["` + marker + `"]}}`, false},
		{"secrets that are not an object", `{"settings":{},"secrets":"` + marker + `"}`, false},
		{"a name it does not declare", `{"settings":{"address":"` + newAddress + `"},"secrets":{"NOT_A_KEY":"` + marker + `"}}`, false},
		{"a name the environment holds", `{"settings":{"address":"` + newAddress + `"},"secrets":{"API_KEY":"` + marker + `"}}`, true},
		{"settings that are refused", `{"settings":{"nothing":"x","address":"` + newAddress + `"},"secrets":{"API_KEY":"` + marker + `"}}`, false},
		{"a setting too long", `{"settings":{"address":"` + strings.Repeat("a", 600) + `"},"secrets":{"API_KEY":"` + marker + `"}}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var opts []apitest.Option
			if tc.env {
				opts = append(opts, apitest.WithSecrets(map[string]map[string]string{"seerr": {"API_KEY": "env-key"}}))
			}
			w := newSecretsWorld(t, opts...)
			client := withPIN(w.alex, alexPIN)
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, w.URL+seerrPath, strings.NewReader(tc.body))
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
			if resp.StatusCode < 400 {
				t.Errorf("%d %s", resp.StatusCode, raw)
			}
			if strings.Contains(string(raw), marker) {
				t.Errorf("the body echoes it: %s", raw)
			}
			for name, values := range resp.Header {
				if strings.Contains(strings.Join(values, ","), marker) {
					t.Errorf("header %s carries it", name)
				}
			}
			if strings.Contains(w.logs.String(), marker) {
				t.Error("it is in the log")
			}
			if rows, err := w.DB.IntegrationSecrets(t.Context(), ""); err != nil || len(rows) != 0 {
				t.Errorf("kept %+v, %v", rows, err)
			}
			w.leaks(t, marker)
		})
	}
}

// What the log says of a combined write: which names, and how the writer
// signed in, never a value.
func TestTheLogSaysWhichKeysWereSetTogether(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	if status, body := w.do(t, w.householdParent, http.MethodPut, seerrPath, wire.IntegrationInput{
		Settings: map[string]string{"address": newAddress}, Secrets: map[string]string{"API_KEY": typedKey},
	}); status != http.StatusOK {
		t.Fatalf("%d %s", status, body)
	}
	entries, err := w.DB.LogEntries(t.Context(), store.LogFilter{Levels: allLevels, Subject: "seerr", Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range entries {
		facts := mustJSON(t, e.Facts)
		found = found || e.Kind == "integration_secret" && strings.Contains(facts, "API_KEY") && strings.Contains(facts, "household sign-in")
	}
	if !found {
		t.Error("no entry names the key and how the writer signed in")
	}
	w.leaks(t, typedKey)
}
