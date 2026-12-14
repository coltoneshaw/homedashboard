package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/coltoneshaw/homedashboard/internal/storetest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	s := New(storetest.Open(t), slog.New(slog.DiscardHandler), "test")
	s.ui = fstest.MapFS{
		"index.html":    {Data: []byte(`<html><script src="/assets/app.js"></script></html>`)},
		"assets/app.js": {Data: []byte("console.log(1)")},
	}
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func do(t *testing.T, method, url string, body any) *http.Response {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, url, r)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func decode[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatalf("decode %T: %v", v, err)
	}
	return v
}

func TestHealth(t *testing.T) {
	ts := newTestServer(t)
	resp := do(t, http.MethodGet, ts.URL+"/api/v1/health", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	h := decode[wire.Health](t, resp)
	if h.Status != "ok" || h.Database != "ok" || h.Version != "test" {
		t.Fatalf("unexpected health: %+v", h)
	}
}

func TestNotesLifecycle(t *testing.T) {
	ts := newTestServer(t)

	resp := do(t, http.MethodPost, ts.URL+"/api/v1/notes", wire.CreateNote{Body: "hello"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: status %d", resp.StatusCode)
	}
	created := decode[wire.Note](t, resp)

	list := decode[wire.NoteList](t, do(t, http.MethodGet, ts.URL+"/api/v1/notes", nil))
	if len(list.Notes) != 1 || list.Notes[0].ID != created.ID {
		t.Fatalf("list: %+v", list)
	}

	path := ts.URL + "/api/v1/notes/" + strconv.FormatInt(created.ID, 10)
	if resp := do(t, http.MethodDelete, path, nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: status %d", resp.StatusCode)
	}
	if resp := do(t, http.MethodDelete, path, nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("second delete: want 404, got %d", resp.StatusCode)
	}
}

// An empty body is refused by huma's validation, from the tags on
// wire.CreateNote, before the handler or the database sees it.
func TestCreateNoteValidates(t *testing.T) {
	ts := newTestServer(t)
	resp := do(t, http.MethodPost, ts.URL+"/api/v1/notes", wire.CreateNote{Body: ""})
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("want 422, got %d", resp.StatusCode)
	}
}

func TestUnknownAPIPathIsJSONNotTheShell(t *testing.T) {
	ts := newTestServer(t)
	resp := do(t, http.MethodGet, ts.URL+"/api/v1/nope", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "json") {
		t.Fatalf("want a JSON error, got %q", ct)
	}
}

func TestClientRoutesServeTheShell(t *testing.T) {
	ts := newTestServer(t)
	for _, p := range []string{"/", "/notes", "/deep/client/route"} {
		resp := do(t, http.MethodGet, ts.URL+p, nil)
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "/assets/app.js") {
			t.Errorf("%s: status %d, body %q", p, resp.StatusCode, body)
		}
		if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
			t.Errorf("%s: shell Cache-Control = %q", p, cc)
		}
	}

	resp := do(t, http.MethodGet, ts.URL+"/assets/app.js", nil)
	if cc := resp.Header.Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Errorf("hashed asset Cache-Control = %q", cc)
	}
}

func TestHealthz(t *testing.T) {
	ts := newTestServer(t)
	if resp := do(t, http.MethodGet, ts.URL+"/healthz", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
}
