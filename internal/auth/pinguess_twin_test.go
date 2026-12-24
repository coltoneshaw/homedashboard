package auth_test

import (
	"errors"
	"net/http"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/httpapi"
)

// Two copies of the server over one database: the guesses made at the same
// screen on both, all at once, never pass the screen's tries. Each copy has
// its own memory, so only the database's lock holds the line.
func TestPinGuessesAcrossTwoCopiesNeverPassTheTries(t *testing.T) {
	t.Parallel()
	a := apitest.Start(t, func(p apitest.Parts) http.Handler {
		return httpapi.New(httpapi.Deps{
			Home: p.Home, Modules: p.Modules, Auth: p.Auth,
			UI: fstest.MapFS{"index.html": {Data: []byte("<html></html>")}},
		}).Handler()
	})
	b := a.Twin(t)
	if a.Auth == b.Auth {
		t.Fatal("the twin shares the first copy's memory")
	}
	ctx := t.Context()
	alex := a.Person(t, "Alex")
	if err := a.Auth.SetPIN(ctx, alex.ID, "1234"); err != nil {
		t.Fatal(err)
	}
	device := a.AsDevice(t).DeviceID

	const each = 10
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		counted int
		refused int
		other   []error
	)
	for _, svc := range []*auth.Service{a.Auth, b.Auth} {
		for range each {
			wg.Go(func() {
				_, _, err := svc.StartPIN(ctx, device, "0000", false)
				mu.Lock()
				defer mu.Unlock()
				pinErr, ok := errors.AsType[*auth.PinError](err)
				switch {
				case !ok:
					other = append(other, err)
				case pinErr.Refused:
					refused++
				default:
					counted++
				}
			})
		}
	}
	wg.Wait()
	if len(other) > 0 {
		t.Fatalf("answers that are not a PIN answer: %v", other)
	}
	if counted != auth.PinShortTries || refused != 2*each-auth.PinShortTries {
		t.Fatalf("%d guesses counted and %d refused, want %d and %d",
			counted, refused, auth.PinShortTries, 2*each-auth.PinShortTries)
	}
	// And the right PIN is refused on either copy while the screen is locked.
	for _, svc := range []*auth.Service{a.Auth, b.Auth} {
		if _, _, err := svc.StartPIN(ctx, device, "1234", false); err == nil {
			t.Fatal("a locked screen took a PIN")
		}
	}
}
