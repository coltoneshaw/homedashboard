package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A save that changes a key or the address checks it once it is kept, and
// the answer is the card as GET /integrations draws it.

const badKey = "tk-0000bad0000bad0000bad0000bad00000"

// checkedSeerr is a Seerr that knows typedKey only, counts the calls it gets
// and, when slow is set, holds each until it is closed.
type checkedSeerr struct {
	*httptest.Server
	calls   atomic.Int32
	slow    chan struct{}
	arrived chan struct{}
}

func newCheckedSeerr(t *testing.T, slow bool) *checkedSeerr {
	t.Helper()
	s := &checkedSeerr{arrived: make(chan struct{}, 8)}
	if slow {
		s.slow = make(chan struct{})
	}
	s.Server = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		s.calls.Add(1)
		if s.slow != nil {
			s.arrived <- struct{}{}
			select {
			case <-s.slow:
			case <-r.Context().Done():
				return
			}
		}
		if r.Header.Get("X-Api-Key") != typedKey {
			rw.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(rw, `{"id":1}`)
	}))
	t.Cleanup(s.Close)
	return s
}

func decodeCard(t *testing.T, body string) wire.Integration {
	t.Helper()
	return apitest.Decode[wire.Integration](t, &http.Response{Body: io.NopCloser(strings.NewReader(body))})
}

// deadAddress is where nothing answers: a dial is refused, so the check
// reports the system as unreachable. It is port 1 on 127.0.0.1, not a port
// this test opened and closed: under t.Parallel another test's listener can
// take a freed port before this one dials it, and the dial then connects to
// someone else's server. Linux hands out listen(0) ports from 32768 to 60999
// only, so no parallel test is given port 1. Nothing in the gate's containers
// listens there (only a root process could bind it, and then the case fails
// loudly rather than passing for the wrong server).
func deadAddress(t *testing.T) string {
	t.Helper()
	return "http://127.0.0.1:1"
}

func TestAKeySaveAnswersWithTheCheckedState(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		// route is how the key is saved: the one write, or the key alone.
		route    string
		key      string
		dead     bool
		testRan  bool
		state    string
		kind     string
		keptKeys int
	}{
		{"a good key alone", "key", typedKey, false, false, kit.IntegrationConnected, "", 1},
		{"a bad key alone", "key", badKey, false, false, kit.IntegrationFailing, kit.FailureWrongKey, 1},
		{"a key and nobody home", "key", typedKey, true, false, kit.IntegrationFailing, kit.FailureUnreachable, 1},
		{"a good key in the one write", "write", typedKey, false, false, kit.IntegrationConnected, "", 1},
		{"a bad key in the one write", "write", badKey, false, false, kit.IntegrationFailing, kit.FailureWrongKey, 1},
		{"a test just ran: the kept state, not a 429", "key", typedKey, false, true, kit.IntegrationReady, "", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSecretsWorld(t)
			pinned := withPIN(w.alex, alexPIN)
			stand := newCheckedSeerr(t, false)
			address := stand.URL
			if tc.dead {
				address = deadAddress(t)
			}
			var status int
			var body string
			switch tc.route {
			case "key":
				if status, body = w.do(t, pinned, http.MethodPut, seerrPath, wire.IntegrationInput{Settings: map[string]string{"address": address}}); status != http.StatusOK {
					t.Fatalf("address: %d %s", status, body)
				}
				if tc.testRan {
					// The address save ran no check (no key yet); a test now holds the gap.
					w.Clock.Advance(2 * testGap)
					if status, body = w.do(t, w.alex, http.MethodPost, seerrPath+"/test", nil); status != http.StatusOK {
						t.Fatalf("test: %d %s", status, body)
					}
				}
				status, body = w.do(t, pinned, http.MethodPut, seerrSecret, wire.IntegrationSecretInput{Value: tc.key})
			default:
				status, body = w.do(t, pinned, http.MethodPut, seerrPath, wire.IntegrationInput{
					Settings: map[string]string{"address": address}, Secrets: map[string]string{"API_KEY": tc.key},
				})
			}
			if status != http.StatusOK {
				t.Fatalf("save: %d %s", status, body)
			}
			card := decodeCard(t, body)
			if card.Key != "seerr" || card.State != tc.state || card.FailureKind != tc.kind {
				t.Errorf("answer: state %q kind %q, want %q %q (%s)", card.State, card.FailureKind, tc.state, tc.kind, card.Failure)
			}
			if tc.state == kit.IntegrationFailing && card.Failure == "" {
				t.Error("a failing answer has no sentence")
			}
			// The answer is what the list says.
			if got := getIntegration(t, w, "seerr"); got.State != card.State || got.FailureKind != card.FailureKind {
				t.Errorf("the list says %q %q", got.State, got.FailureKind)
			}
			// The save stands whatever the check said.
			if got := typedNames(t, w, "seerr"); len(got) != tc.keptKeys {
				t.Errorf("kept keys %v", got)
			}
			w.leaks(t, tc.key)
		})
	}
}

func TestClearingAKeyAnswersWithTheCard(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	pinned := withPIN(w.alex, alexPIN)
	stand := newCheckedSeerr(t, false)
	if status, body := w.do(t, pinned, http.MethodPut, seerrPath, wire.IntegrationInput{
		Settings: map[string]string{"address": stand.URL}, Secrets: map[string]string{"API_KEY": typedKey},
	}); status != http.StatusOK {
		t.Fatalf("set up: %d %s", status, body)
	}
	w.Clock.Advance(2 * testGap)
	status, body := w.do(t, pinned, http.MethodDelete, seerrSecret, nil)
	if status != http.StatusOK {
		t.Fatalf("clear: %d %s", status, body)
	}
	if card := decodeCard(t, body); card.State != kit.IntegrationNeedsSetup {
		t.Errorf("after clearing: %q", card.State)
	}
}

func TestASettingsOnlySaveRunsNoCheck(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	pinned := withPIN(w.alex, alexPIN)
	stand := newCheckedSeerr(t, false)
	if status, body := w.do(t, pinned, http.MethodPut, seerrPath, wire.IntegrationInput{
		Settings: map[string]string{"address": stand.URL}, Secrets: map[string]string{"API_KEY": typedKey},
	}); status != http.StatusOK {
		t.Fatalf("set up: %d %s", status, body)
	}
	before := stand.calls.Load()
	w.Clock.Advance(2 * testGap)
	// The same address and no key: nothing that says where or how to reach it changed.
	status, body := w.do(t, w.alex, http.MethodPut, seerrPath, wire.IntegrationInput{Settings: map[string]string{"address": stand.URL}})
	if status != http.StatusOK {
		t.Fatalf("settings: %d %s", status, body)
	}
	if got := stand.calls.Load(); got != before {
		t.Errorf("a settings-only save asked Seerr %d times", got-before)
	}
}

// The check runs after the commit: while Seerr is slow to answer it, another
// save of the same integration is not held up.
func TestNoCheckRunsInsideTheLock(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	pinned := withPIN(w.alex, alexPIN)
	stand := newCheckedSeerr(t, true)
	if status, body := w.do(t, pinned, http.MethodPut, seerrPath, wire.IntegrationInput{Settings: map[string]string{"address": stand.URL}}); status != http.StatusOK {
		t.Fatalf("address: %d %s", status, body)
	}
	var wg sync.WaitGroup
	slowDone := make(chan wire.Integration, 1)
	wg.Go(func() {
		resp := apitest.Do(t, pinned, http.MethodPut, seerrSecret, wire.IntegrationSecretInput{Value: typedKey})
		slowDone <- apitest.Decode[wire.Integration](t, resp)
	})
	select {
	case <-stand.arrived:
	case <-time.After(30 * time.Second):
		t.Fatal("the check never reached Seerr")
	}
	// The first save is now waiting on Seerr. A second save takes the same
	// row's lock and must come back at once.
	second := make(chan int, 1)
	wg.Go(func() {
		resp := apitest.Do(t, pinned, http.MethodPut, seerrPath, wire.IntegrationInput{Settings: map[string]string{"address": stand.URL}})
		_ = resp.Body.Close()
		second <- resp.StatusCode
	})
	select {
	case status := <-second:
		if status != http.StatusOK {
			t.Errorf("second save: %d", status)
		}
	case <-time.After(20 * time.Second):
		t.Error("a second save waited for the first one's check")
	}
	close(stand.slow)
	wg.Wait()
	if card := <-slowDone; card.State != kit.IntegrationConnected {
		t.Errorf("the slow save answered %q", card.State)
	}
}
