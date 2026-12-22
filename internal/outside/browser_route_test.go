package outside_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// The browser can be sent to a different address from the one the app calls.
func TestRerouteBrowser(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		browser bool
		want    string
	}{
		{"calls and the browser share the stand-in's address", false, "http://mock:8501/oauth/authorize?x=1"},
		{"the browser gets its own address", true, "http://localhost:8501/oauth/authorize?x=1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r, err := outside.NewRuntime("test", "")
			if err != nil {
				t.Fatal(err)
			}
			r.Reroute("https://app.ynab.com", "http://mock:8501")
			if tc.browser {
				r.RerouteBrowser("https://app.ynab.com", "http://localhost:8501")
			}
			if got := r.Routed("https://app.ynab.com/oauth/authorize?x=1"); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			if !r.Rerouted("https://app.ynab.com/oauth/authorize") {
				t.Fatal("not rerouted")
			}
		})
	}
}
