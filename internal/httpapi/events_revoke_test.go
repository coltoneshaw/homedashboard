package httpapi

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Revoking a service token ends every event stream it opened at once, on this
// copy and on another, and no other stream: another token's and a person's
// go on and hear the revoke.
func TestRevokingATokenClosesItsOpenEventStreams(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// reader is who opens the stream: the revoked token, another token
		// or a person.
		reader string
		// onTwin opens the stream on the other copy; the revoke is always made
		// on the first.
		onTwin bool
		closed bool
	}{
		{"the revoked token, same copy", "revoked", false, true},
		{"the revoked token, other copy", "revoked", true, true},
		{"another token, same copy", "other", false, false},
		{"another token, other copy", "other", true, false},
		{"a person, same copy", "person", false, false},
		{"a person, other copy", "person", true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			env, url := ts.Env, ts.URL
			if tt.onTwin {
				b := ts.Twin(t)
				env, url = b, b.URL
			}
			revoked := makeToken(t, ts.Env, "Revoked")
			other := makeToken(t, ts.Env, "Other")

			var reader *apitest.Client
			switch tt.reader {
			case "revoked":
				reader = env.Anonymous().With("Authorization", "Bearer "+revoked.Secret)
			case "other":
				reader = env.Anonymous().With("Authorization", "Bearer "+other.Secret)
			default:
				reader = env.AsPerson(t, ts.Person(t, "Fi").ID)
			}
			messages := stream(t, reader, url)
			if hello := next(t, messages); hello.event != "hello" {
				t.Fatalf("first message %+v", hello)
			}

			resp := apitest.Do(t, ts.AsParent(t), http.MethodDelete, fmt.Sprintf("/api/v1/tokens/%d", revoked.Token.ID), nil)
			apitest.WantStatus(t, resp, http.StatusNoContent)
			ts.Bus.Publish(t.Context(), events.Event{Type: "all.done", Topics: []string{"all"}})

			if tt.closed {
				wantEnded(t, messages)
				return
			}
			if got := next(t, messages); got.event != "change" || !contains(got.data, "token.revoked") {
				t.Fatalf("the revoke: %+v", got)
			}
			if got := next(t, messages); got.event != "change" || !contains(got.data, "all.done") {
				t.Fatalf("after the revoke: %+v", got)
			}
		})
	}
}

// makeToken makes a read token through the first copy.
func makeToken(t *testing.T, ts *apitest.Env, name string) wire.ApiTokenCreated {
	t.Helper()
	resp := apitest.Do(t, ts.AsParentWithPIN(t), http.MethodPost, "/api/v1/tokens", wire.ApiTokenInput{Name: name, Scope: "read"})
	apitest.WantStatus(t, resp, http.StatusCreated)
	return apitest.Decode[wire.ApiTokenCreated](t, resp)
}

// wantEnded waits for the stream to end with nothing more sent, ignoring
// pings.
func wantEnded(t *testing.T, messages <-chan liveMessage) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case msg, open := <-messages:
			if !open {
				return
			}
			if msg.event != "ping" {
				t.Fatalf("the stream was sent %+v after the revoke", msg)
			}
		case <-deadline:
			t.Fatal("the stream did not end within 5 seconds")
		}
	}
}
