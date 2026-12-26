package push_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/push"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/webpush"
)

func TestThePushServiceAnswers(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, method string
		size, want   int
	}{
		{"a push", http.MethodPost, 600, http.StatusCreated},
		{"one too large", http.MethodPost, 5000, http.StatusRequestEntityTooLarge},
		{"a read", http.MethodGet, 0, http.StatusMethodNotAllowed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := httptest.NewRecorder()
			r := httptest.NewRequestWithContext(t.Context(), tc.method, "/a-phone", strings.NewReader(strings.Repeat("x", tc.size)))
			push.New(time.Now).ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("answered %d, want %d", w.Code, tc.want)
			}
		})
	}
}

// Every push service the server may call is one a test server never reaches.
func TestAddressesAreEveryPushService(t *testing.T) {
	t.Parallel()
	left := []webpush.Service{webpush.ServiceApple, webpush.ServiceGoogle, webpush.ServiceMozilla}
	for _, address := range push.Addresses() {
		e, err := webpush.ParseEndpoint(address + "/a-phone")
		if err != nil {
			t.Fatalf("%s is not a push service", address)
		}
		left = slices.DeleteFunc(left, func(s webpush.Service) bool { return s == e.Service() })
		if !slices.Contains(apitest.RealSystems(), address) {
			t.Errorf("%s is not one of apitest's real systems", address)
		}
	}
	if len(left) != 0 {
		t.Errorf("no address of %v", left)
	}
}

// A server started with a stand-in's address sends that system's calls there.
// None may be a push service, or a phone's real address would be sent to it.
func TestNoStandInIsAPushService(t *testing.T) {
	t.Parallel()
	for _, in := range modules.StandIns() {
		for _, route := range in.Routes {
			if _, err := webpush.ParseEndpoint(strings.TrimSuffix(route.From, "/") + "/a-phone"); err == nil {
				t.Errorf("%s reroutes a push service", in.Variable)
			}
		}
	}
}
