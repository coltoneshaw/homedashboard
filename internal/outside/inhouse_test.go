package outside

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestAnInHouseCallDialsOnlyInsideTheHouse(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		address string
		allowed bool
	}{
		{"loopback", "127.0.0.1:8080", true},
		{"loopback v6", "[::1]:8080", true},
		{"private ten", "10.1.2.3:8080", true},
		{"private 192", "192.168.1.20:8080", true},
		{"unique local v6", "[fd00::5]:8080", true},
		{"public", "8.8.8.8:443", false},
		{"public mapped in v6", "[::ffff:8.8.8.8]:443", false},
		{"link local metadata", "169.254.169.254:80", false},
		{"unspecified", "0.0.0.0:8080", false},
		{"shared carrier space", "100.64.0.1:8080", false},
		{"not an address", "hear:8080", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := inHouseOnly("tcp", c.address, nil)
			if c.allowed && err != nil {
				t.Fatalf("%s was refused: %v", c.address, err)
			}
			if !c.allowed && !errors.Is(err, errNotInHouse) {
				t.Fatalf("%s was let through: %v", c.address, err)
			}
		})
	}
}

func TestAnInHouseClientSkipsTheProxy(t *testing.T) {
	t.Parallel()
	// The environment's proxy is read once per process and skips loopback,
	// so setting HTTPS_PROXY here proves nothing: the transport is checked.
	transport, ok := NewClient("test").InHouse().http.Transport.(*http.Transport)
	if !ok {
		t.Fatal("the in-house client has no transport of its own")
	}
	if transport.Proxy != nil {
		t.Fatal("the in-house client would use a proxy")
	}
	if transport.DialContext == nil {
		t.Fatal("the in-house client dials without the guard")
	}
}

func TestAnInHouseCallFollowsNoRedirect(t *testing.T) {
	t.Parallel()
	var landed atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		landed.Store(true)
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(target.Close)
	system := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(system.Close)

	_, err := NewClient("test").InHouse().Bytes(t.Context(), Call{URL: system.URL})
	if StatusOf(err) != http.StatusTemporaryRedirect {
		t.Fatalf("got %v, want the redirect itself", err)
	}
	if landed.Load() {
		t.Fatal("the in-house call was followed to the redirect target")
	}
}

func TestAnInHouseCallSendsRawBytes(t *testing.T) {
	t.Parallel()
	var got atomic.Value
	system := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.Store(r.Header.Get("Content-Type"))
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(system.Close)

	if _, err := NewClient("test").InHouse().Bytes(t.Context(),
		Call{Method: http.MethodPost, URL: system.URL, Raw: []byte("x"), ContentType: "audio/wav"}); err != nil {
		t.Fatalf("a loopback call was refused: %v", err)
	}
	if got.Load() != "audio/wav" {
		t.Fatalf("content type %v", got.Load())
	}
}
