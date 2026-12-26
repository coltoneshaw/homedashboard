package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// secrets are the values that must never reach the output.
const (
	testPIN    = "9731"
	testCookie = "cookie-value-never-printed"
)

// fakeHome is a server with a tiny openapi document: one good route, one
// that fails, one with a path parameter the walk has no source for.
func fakeHome(t *testing.T, posts *[]string) *httptest.Server {
	t.Helper()
	doc := map[string]any{"paths": map[string]any{
		"/people":        map[string]any{"get": map[string]any{}},
		"/boom":          map[string]any{"get": map[string]any{}},
		"/nowhere/{id}":  map[string]any{"get": map[string]any{"parameters": []any{map[string]any{"name": "id", "in": "path", "required": true}}}},
		"/session/pin":   map[string]any{"post": map[string]any{}},
		"/people/{id}/x": map[string]any{"delete": map[string]any{}},
	}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/openapi.json", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(doc)
	})
	mux.HandleFunc("GET /api/v1/people", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"people":[{"id":7,"name":"Sam","role":"parent"}]}`))
	})
	mux.HandleFunc("GET /api/v1/boom", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	mux.HandleFunc("POST /api/v1/session/pin", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			PIN      string `json:"pin"`
			PersonID int64  `json:"personId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		c, err := r.Cookie("device")
		if err != nil || c.Value != testCookie || body.PIN != testPIN || body.PersonID != 7 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		*posts = append(*posts, r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// writeState writes a storage-state file holding the device cookie.
func writeState(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunWalksAndCounts(t *testing.T) {
	t.Parallel()
	var posts []string
	srv := fakeHome(t, &posts)
	state := writeState(t, `{"cookies":[{"name":"device","value":"`+testCookie+`","path":"/"}]}`)
	env := map[string]string{"WALK_STATE": state, "WALK_PERSON": "Sam", "WALK_PIN": testPIN}
	var out bytes.Buffer
	failed, err := run(context.Background(), &out, srv.URL, func(k string) string { return env[k] })
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	text := out.String()
	if failed != 1 {
		t.Errorf("failed = %d, want 1\n%s", failed, text)
	}
	for _, want := range []string{"200 /people\n", "500 /boom FAILED\n", "not walked /nowhere/{id}\n", "walked 2, not walked 1, failed 1\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("output lacks %q:\n%s", want, text)
		}
	}
	for _, secret := range []string{testPIN, testCookie, state} {
		if strings.Contains(text, secret) {
			t.Errorf("output names a secret: %s", text)
		}
	}
	if len(posts) != 1 {
		t.Errorf("posts = %v, want one sign-in", posts)
	}
}

func TestRunRefuses(t *testing.T) {
	t.Parallel()
	good := writeState(t, `{"cookies":[{"name":"device","value":"`+testCookie+`"}]}`)
	empty := writeState(t, `{"cookies":[]}`)
	notJSON := writeState(t, `device=`+testCookie)
	full := map[string]string{"WALK_STATE": good, "WALK_PERSON": "7", "WALK_PIN": testPIN}
	with := func(k, v string) map[string]string {
		m := map[string]string{}
		for a, b := range full {
			m[a] = b
		}
		m[k] = v
		return m
	}
	cases := []struct {
		name, base string
		env        map[string]string
		want       string
	}{
		{"another machine", "http://192.168.1.10:8080", full, "not this machine"},
		{"a name on the network", "http://home.example:8080", full, "not this machine"},
		{"https", "https://127.0.0.1:8080", full, "want http://host:port"},
		{"no port", "http://127.0.0.1", full, "want http://host:port"},
		{"a path", "http://127.0.0.1:8080/x", full, "want http://host:port"},
		{"no state", "http://127.0.0.1:1", with("WALK_STATE", ""), "WALK_STATE is not set"},
		{"no person", "http://127.0.0.1:1", with("WALK_PERSON", ""), "WALK_PERSON is not set"},
		{"no pin", "http://127.0.0.1:1", with("WALK_PIN", ""), "WALK_PIN is not set"},
		{"state without cookies", "http://127.0.0.1:1", with("WALK_STATE", empty), "WALK_STATE: no cookies"},
		{"state not json", "http://127.0.0.1:1", with("WALK_STATE", notJSON), "WALK_STATE: not a storage-state file"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			_, err := run(context.Background(), &out, tc.base, func(k string) string { return tc.env[k] })
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
			for _, secret := range []string{testPIN, testCookie} {
				if strings.Contains(err.Error(), secret) || strings.Contains(out.String(), secret) {
					t.Errorf("a secret leaked: %v", err)
				}
			}
		})
	}
}

// passed records what reached the transport behind the guard.
type passed struct{ seen []string }

// RoundTrip answers 204 to anything the guard let through.
func (p *passed) RoundTrip(req *http.Request) (*http.Response, error) {
	p.seen = append(p.seen, req.Method+" "+req.URL.Path)
	return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody, Request: req}, nil
}

func TestGuardLetsThroughGETAndOnePIN(t *testing.T) {
	t.Parallel()
	cases := []struct {
		method, path string
		ok           bool
	}{
		{http.MethodGet, "/api/v1/people", true},
		{http.MethodPost, pinPath, true},
		{http.MethodPost, pinPath, false},
		{http.MethodPost, "/api/v1/session/device", false},
		{http.MethodPost, "/api/v1/session/sign-out", false},
		{http.MethodDelete, "/api/v1/people/7", false},
		{http.MethodPut, "/api/v1/people/7", false},
		{http.MethodPatch, "/api/v1/people/7", false},
		{http.MethodGet, "/api/v1/health", true},
	}
	next := &passed{}
	g := &guard{next: next}
	for i, tc := range cases {
		req := httptest.NewRequest(tc.method, "http://127.0.0.1:1"+tc.path, nil)
		res, err := g.RoundTrip(req)
		if res != nil {
			_ = res.Body.Close()
		}
		if (err == nil) != tc.ok {
			t.Errorf("%d %s %s: err = %v, want ok %v", i, tc.method, tc.path, err, tc.ok)
		}
	}
	if len(next.seen) != 3 {
		t.Errorf("reached the server: %v, want 3", next.seen)
	}
}
