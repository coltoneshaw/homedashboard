package httpserver

import (
	"net/http"
	"testing"
	"time"
)

func TestNewCarriesEveryTimeout(t *testing.T) {
	t.Parallel()
	handler := http.NewServeMux()
	srv := New("127.0.0.1:0", handler, Timeouts{
		ReadHeader: time.Second, Read: 2 * time.Second, Write: 3 * time.Second, Idle: 4 * time.Second,
	})
	if srv.Addr != "127.0.0.1:0" || srv.Handler != handler {
		t.Fatalf("address or handler not set: %+v", srv)
	}
	if srv.ReadHeaderTimeout != time.Second || srv.ReadTimeout != 2*time.Second ||
		srv.WriteTimeout != 3*time.Second || srv.IdleTimeout != 4*time.Second {
		t.Fatalf("timeouts not carried: %+v", srv)
	}
}

// A server with no limit on reading headers can be held open forever by a
// client that never finishes sending them.
func TestDefaultsLeaveNoTimeoutUnset(t *testing.T) {
	t.Parallel()
	if Defaults.ReadHeader <= 0 || Defaults.Read <= 0 || Defaults.Write <= 0 || Defaults.Idle <= 0 {
		t.Fatalf("a default timeout is unset: %+v", Defaults)
	}
}
