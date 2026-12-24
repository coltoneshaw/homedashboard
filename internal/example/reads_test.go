package example_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestAPostThatOnlyReadsLeavesNoRowInTheLog holds kit.Reads to what it says:
// the answer is the plants found, nothing is told, and neither an answer nor
// a refusal of it is in Admin's logs, where a change is.
func TestAPostThatOnlyReadsLeavesNoRowInTheLog(t *testing.T) {
	t.Parallel()
	y := newYard(t)
	wall := y.env.AsDevice(t)
	events := y.env.Published(t)
	events()

	for _, tc := range []struct {
		name   string
		body   string
		status int
	}{
		{"found", "fer", http.StatusOK},
		{"nothing found", "zzz", http.StatusOK},
		{"empty", "", http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, "/api/v1/plants/find", map[string]string{"text": tc.body}), tc.status)
		})
	}
	resp := apitest.Do(t, wall, http.MethodPost, "/api/v1/plants/find", map[string]string{"text": "fer"})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[struct {
		Names []string `json:"names"`
	}](t, resp).Names; !slices.Equal(got, []string{"Fern"}) {
		t.Fatalf("found %v", got)
	}
	if got := events(); len(got) != 0 {
		t.Fatalf("a read told %v", got)
	}

	// A change made right after is in the log, so the log is being written.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, "/api/v1/plants/Basil/watered", nil), http.StatusOK)
	logs := apitest.Decode[wire.LogList](t, apitest.Do(t, y.env.AsParent(t), http.MethodGet,
		"/api/v1/logs?source=api&level=debug,info,warn,error", nil)).Entries
	var watered bool
	for _, e := range logs {
		if e.Kind == "find-plants" {
			t.Fatalf("the read is in the log: %+v", e)
		}
		watered = watered || e.Kind == "water-plant"
	}
	if !watered {
		t.Fatalf("the watering is not in the log: %d entries", len(logs))
	}
}
