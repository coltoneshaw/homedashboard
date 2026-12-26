package outside

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A call's own Timeout wins over the client's limit, for that call only.
func TestACallMayCarryItsOwnLimit(t *testing.T) {
	t.Parallel()
	slow := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(300 * time.Millisecond):
		}
	}))
	t.Cleanup(slow.Close)
	client := NewClient("test").InHouse()
	// Stands in for the 10s, so the test does not take them.
	client.http.Timeout = 50 * time.Millisecond

	for _, tc := range []struct {
		name string
		call Call
		ok   bool
	}{
		{"the client's limit", Call{URL: slow.URL}, false},
		{"a longer limit of its own", Call{URL: slow.URL, Timeout: 5 * time.Second}, true},
		{"the next call is back to the client's", Call{URL: slow.URL}, false},
		{"a shorter limit of its own", Call{URL: slow.URL, Timeout: time.Millisecond}, false},
	} {
		_, err := client.Bytes(t.Context(), tc.call)
		if tc.ok != (err == nil) || (!tc.ok && !errors.Is(err, ErrUnreachable)) {
			t.Fatalf("%s: %v", tc.name, err)
		}
	}
}
