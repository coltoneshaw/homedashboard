package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// sendAtOnce sends every request together, released by one start gate rather
// than a wait, and returns each answer's status and body in order. A request
// that cannot be sent fails the test after the others are done.
func sendAtOnce(t *testing.T, w *secretsWorld, c *apitest.Client, requests []sentRequest) []sent {
	t.Helper()
	start := make(chan struct{})
	out := make([]sent, len(requests))
	var wg sync.WaitGroup
	for i, r := range requests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var body io.Reader
			if r.body != nil {
				raw, err := json.Marshal(r.body)
				if err != nil {
					out[i].err = err
					return
				}
				body = bytes.NewReader(raw)
			}
			req, err := http.NewRequestWithContext(t.Context(), r.method, w.URL+r.path, body)
			if err != nil {
				out[i].err = err
				return
			}
			req.Header.Set("Content-Type", "application/json")
			c.Sign(req)
			<-start
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				out[i].err = err
				return
			}
			raw, err := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			out[i] = sent{status: resp.StatusCode, body: string(raw), err: err}
		}()
	}
	close(start)
	wg.Wait()
	for i := range out {
		if out[i].err != nil {
			t.Fatalf("request %d: %v", i, out[i].err)
		}
	}
	return out
}

type sentRequest struct {
	method, path string
	body         any
}

type sent struct {
	status int
	body   string
	err    error
}

const rounds = 15

// A clear of a typed key and a typing of it, sent together, both take the
// row's lock in the same order: neither is a 500, and what is left is one
// of the two outcomes, never a mixture.
func TestAClearAndATypingAtTheSameTimeNeverFail(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	pinned := withPIN(w.alex, alexPIN)
	for round := range rounds {
		answers := sendAtOnce(t, w, pinned, []sentRequest{
			{http.MethodPut, seerrSecret, wire.IntegrationSecretInput{Value: typedKey}},
			{http.MethodDelete, seerrSecret, nil},
		})
		for i, a := range answers {
			if a.status != http.StatusNoContent {
				t.Fatalf("round %d request %d: %d %s", round, i, a.status, a.body)
			}
		}
		if rows, err := w.DB.IntegrationSecrets(t.Context(), "seerr"); err != nil || len(rows) > 1 {
			t.Fatalf("round %d: %+v, %v", round, rows, err)
		}
	}
	w.leaks(t, typedKey)
}

// A key typed as the address moves takes the lock first: neither is a 500,
// a key typed before the move never survives it, and a typed key that is
// left was typed after the move, for the new address. A clear against a
// typing is the test above.
func TestAKeyTypedAsTheAddressMovesNeverFollowsIt(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	pinned := withPIN(w.alex, alexPIN)
	const path = "/api/v1/integrations/mealie"
	for round := range rounds {
		address := "http://mealie-" + string(rune('a'+round)) + ".example"
		if err := w.DB.IntegrationSet(t.Context(), "mealie", map[string]string{"address": "http://old.example"}); err != nil {
			t.Fatal(err)
		}
		// Typed before the move, under a name nothing in the round writes.
		if err := w.DB.IntegrationSecretSet(t.Context(), "mealie", "OLD_TOKEN", "sealed-before", nil); err != nil {
			t.Fatal(err)
		}
		if err := w.DB.IntegrationSecretSet(t.Context(), "mealie", "API_TOKEN", "sealed-before", nil); err != nil {
			t.Fatal(err)
		}
		// The test clock is fixed: a key typed in the round is stamped after
		// these, and one typed before it is not.
		before := w.Clock.Now()
		w.Clock.Advance(time.Second)
		answers := sendAtOnce(t, w, pinned, []sentRequest{
			{http.MethodPut, path + "/secrets/API_TOKEN", wire.IntegrationSecretInput{Value: typedKey}},
			{http.MethodPut, path, wire.IntegrationInput{Settings: map[string]string{"address": address}}},
		})
		for i, a := range answers {
			if a.status >= http.StatusInternalServerError || a.status >= 300 && a.status != http.StatusNoContent {
				t.Fatalf("round %d request %d: %d %s", round, i, a.status, a.body)
			}
		}
		rows, err := w.DB.IntegrationSecrets(t.Context(), "mealie")
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			if row.Name == "OLD_TOKEN" || row.Sealed == "sealed-before" {
				t.Fatalf("round %d: %s, typed for the old address, is still there", round, row.Name)
			}
			if !row.SetAt.After(before) {
				t.Fatalf("round %d: %s was typed before the move and is still there", round, row.Name)
			}
		}
	}
}
