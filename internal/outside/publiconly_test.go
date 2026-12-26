package outside

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestAPublicOnlyCallDialsOnlyTheOpenInternet(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		address string
		allowed bool
	}{
		{"public", "8.8.8.8:443", true},
		{"public v6", "[2606:4700::1111]:443", true},
		{"public mapped in v6", "[::ffff:8.8.8.8]:443", true},
		{"loopback", "127.0.0.1:443", false},
		{"loopback v6", "[::1]:443", false},
		{"private ten", "10.1.2.3:443", false},
		{"private 172", "172.16.0.9:443", false},
		{"private 192", "192.168.1.20:443", false},
		{"private mapped in v6", "[::ffff:192.168.1.20]:443", false},
		{"private written as v6", "[::192.168.1.20]:443", false},
		{"unique local v6", "[fd00::5]:443", false},
		{"link local metadata", "169.254.169.254:443", false},
		{"link local v6", "[fe80::1]:443", false},
		{"link local v6 with a zone", "[fe80::1%eth0]:443", false},
		{"site local v6", "[fec0::1]:443", false},
		{"shared carrier space", "100.64.0.1:443", false},
		{"unspecified", "0.0.0.0:443", false},
		{"unspecified v6", "[::]:443", false},
		{"this network", "0.1.2.3:443", false},
		{"protocol assignments", "192.0.0.8:443", false},
		{"benchmark", "198.19.0.1:443", false},
		{"multicast", "224.0.0.251:443", false},
		{"multicast v6", "[ff02::1]:443", false},
		{"reserved", "240.0.0.1:443", false},
		{"broadcast", "255.255.255.255:443", false},
		{"private inside NAT64", "[64:ff9b::c0a8:114]:443", false},
		{"local NAT64", "[64:ff9b:1::1]:443", false},
		{"private inside 6to4", "[2002:c0a8:114::1]:443", false},
		{"Teredo", "[2001:0:1::1]:443", false},
		{"not an address", "push:443", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := publicOnly("tcp", c.address, nil)
			if c.allowed && err != nil {
				t.Fatalf("%s was refused: %v", c.address, err)
			}
			if !c.allowed && !errors.Is(err, errNotPublic) {
				t.Fatalf("%s was let through: %v", c.address, err)
			}
		})
	}
}

// listener is a server that counts what reached it and answers a redirect
// to itself, which must not be followed.
func listener(t *testing.T) (string, *atomic.Int32) {
	t.Helper()
	var reached atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached.Add(1)
		http.Redirect(w, r, "/again", http.StatusTemporaryRedirect)
	}))
	t.Cleanup(server.Close)
	return server.URL, &reached
}

func TestAPublicOnlyCallToThisMachineNeverConnects(t *testing.T) {
	t.Parallel()
	address, reached := listener(t)
	// A route for somewhere else does not open the way to this address.
	client := NewClient("test")
	client.routes = map[string]string{"https://push.example": address}
	client = client.PublicOnly()

	_, err := client.Bytes(t.Context(), Call{URL: address})
	if !errors.Is(err, ErrUnreachable) || StatusOf(err) != 0 {
		t.Fatalf("got %v, want no answer", err)
	}
	if reached.Load() != 0 {
		t.Fatal("a public-only call reached a loopback address")
	}
}

func TestAPublicOnlyCallReachesAStandInAndFollowsNoRedirect(t *testing.T) {
	t.Parallel()
	address, reached := listener(t)
	client := NewClient("test")
	client.routes = map[string]string{"https://push.example": address}

	_, err := client.PublicOnly().Bytes(t.Context(), Call{Method: http.MethodPost, URL: "https://push.example/a"})
	if StatusOf(err) != http.StatusTemporaryRedirect {
		t.Fatalf("got %v, want the redirect itself", err)
	}
	if reached.Load() != 1 {
		t.Fatalf("the stand-in was reached %d times, want once", reached.Load())
	}
}

func TestAPublicOnlyClientSkipsTheProxy(t *testing.T) {
	t.Parallel()
	transport, ok := NewClient("test").PublicOnly().http.Transport.(*http.Transport)
	if !ok {
		t.Fatal("the public-only client has no transport of its own")
	}
	if transport.Proxy != nil {
		t.Fatal("the public-only client would use a proxy")
	}
}

func TestAHiddenPathIsInNeitherTheTraceNorAnError(t *testing.T) {
	t.Parallel()
	const marker = "marker-path"
	refusing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"no such thing as ` + r.URL.Path + `"}`))
	}))
	t.Cleanup(refusing.Close)
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()

	cases := []struct {
		name, url string
		traced    bool
	}{
		{"refused", refusing.URL + "/" + marker, true},
		{"nothing there", gone.URL + "/" + marker, true},
		{"not a web address", "ftp://push.example/" + marker, false},
		{"unreadable", "https://push.example/%zz" + marker, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			ctx, trace := Traced(t.Context())
			_, err := NewClient("test").Bytes(ctx, Call{URL: c.url, HidePath: true, NoNote: true})
			if err == nil {
				t.Fatal("the call worked")
			}
			if strings.Contains(err.Error(), marker) {
				t.Errorf("the error has the path: %v", err)
			}
			made, _ := trace.Made()
			if (len(made) == 1) != c.traced {
				t.Fatalf("%d calls were traced", len(made))
			}
			for _, call := range made {
				if call.Path != "" || strings.Contains(call.Note, marker) {
					t.Errorf("the trace has the path: %+v", call)
				}
				if call.Host == "" {
					t.Error("the trace lost the host")
				}
			}
		})
	}
}
