package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
)

// openAPIFile is the committed copy of the document the server serves, from
// this package's directory.
const openAPIFile = "../../api/openapi.json"

// TestOpenAPIDocumentIsCommitted holds api/openapi.json to what the server
// serves, so a change to the API shows in review as a change to its
// document. `make openapi` rewrites the file, and the frontend's route table
// (web/src/lib/routes.ts) with it.
func TestOpenAPIDocumentIsCommitted(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	resp := apitest.Do(t, ts.Anonymous(), http.MethodGet, "/api/v1/openapi.json", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	// Through a map and back: keys sorted, so the file only changes when the
	// API does.
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	var served bytes.Buffer
	enc := json.NewEncoder(&served)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		t.Fatal(err)
	}

	parsed, _ := doc.(map[string]any)
	routes := routesTS(t, parsed)

	if os.Getenv("UPDATE_OPENAPI") != "" {
		if err := os.MkdirAll(filepath.Dir(openAPIFile), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(openAPIFile, served.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(routesFile, []byte(routes), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if current, err := os.ReadFile(routesFile); err != nil || string(current) != routes {
		t.Error("web/src/lib/routes.ts is stale: run `make openapi` and commit the result")
	}
	committed, err := os.ReadFile(openAPIFile)
	if err != nil {
		t.Fatalf("no committed document: run `make openapi` and commit api/openapi.json: %v", err)
	}
	if !bytes.Equal(committed, served.Bytes()) {
		t.Fatal("api/openapi.json is stale: run `make openapi` and commit the result")
	}
}
