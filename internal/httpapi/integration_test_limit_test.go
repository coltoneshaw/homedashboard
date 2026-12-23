package httpapi

import (
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
)

// A connection test is one at a time and one every few seconds, per
// integration, answered 429 with a fixed sentence.
func TestIntegrationTestsAreLimited(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	path := "/api/v1/integrations/ynab/test"
	ask := func(path string) (int, string) {
		resp := apitest.Do(t, w.alex, http.MethodPost, path, nil)
		if resp.StatusCode == http.StatusTooManyRequests {
			return resp.StatusCode, apitest.WantProblem(t, resp, http.StatusTooManyRequests)
		}
		_ = resp.Body.Close()
		return resp.StatusCode, ""
	}

	if status, _ := ask(path); status != http.StatusOK {
		t.Fatalf("first test: %d", status)
	}
	// Under the gap: refused, though no real time passed.
	w.Clock.Advance(testGap - time.Second)
	if status, sentence := ask(path); status != http.StatusTooManyRequests || sentence != testTooSoon {
		t.Fatalf("too soon: %d %q", status, sentence)
	}
	// Another integration is not held back.
	if status, _ := ask("/api/v1/integrations/seerr/test"); status != http.StatusOK {
		t.Fatalf("another integration: %d", status)
	}
	// The gap is counted from the test that began, not from the refusal.
	w.Clock.Advance(2 * time.Second)
	if status, _ := ask(path); status != http.StatusOK {
		t.Fatalf("after the gap: %d", status)
	}
}

// One at a time: a second test while one runs is refused, a finished one
// frees the key.
func TestTestLimitOneAtATime(t *testing.T) {
	t.Parallel()
	var l testLimit
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	if s := l.begin("a", now); s != "" {
		t.Fatalf("first: %q", s)
	}
	if s := l.begin("a", now.Add(time.Hour)); s != testRunning {
		t.Fatalf("while running: %q", s)
	}
	l.end("a")
	if s := l.begin("a", now.Add(time.Second)); s != testTooSoon {
		t.Fatalf("inside the gap: %q", s)
	}
	if s := l.begin("a", now.Add(testGap)); s != "" {
		t.Fatalf("after the gap: %q", s)
	}
}
