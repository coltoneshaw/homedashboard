package httpapi

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestAPINIsFourToEightDigits sets a PIN of each length over the four-digit
// one a parent already has, and signs in with it.
func TestAPINIsFourToEightDigits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, pin string
		want      int
	}{
		{"three", "597", http.StatusUnprocessableEntity},
		{"four", "5973", http.StatusNoContent},
		{"six", "597310", http.StatusNoContent},
		{"eight", "59731068", http.StatusNoContent},
		{"nine", "597310684", http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			alex, _, _ := pinPeople(t, ts)
			wall := ts.AsDevice(t)
			// The PIN set before is four digits and still signs in.
			apitest.WantStatus(t, pinSignIn(t, wall, alexPIN), http.StatusOK)

			set := apitest.Do(t, withPIN(ts.AsPerson(t, alex.ID), alexPIN), http.MethodPut,
				"/api/v1/people/"+itoa(alex.ID)+"/pin", wire.SetPin{PIN: tc.pin})
			apitest.WantStatus(t, set, tc.want)

			opens, refused := tc.pin, alexPIN
			if tc.want != http.StatusNoContent {
				opens, refused = alexPIN, tc.pin
			}
			apitest.WantStatus(t, pinSignIn(t, wall, refused), http.StatusUnauthorized)
			apitest.WantStatus(t, pinSignIn(t, wall, opens), http.StatusOK)
		})
	}
}

// TestAWrongPINAnswersTheSameAtAnyLength holds that the answer to a wrong
// PIN never says that it was too short or too long to be anyone's.
func TestAWrongPINAnswersTheSameAtAnyLength(t *testing.T) {
	t.Parallel()
	for _, pin := range []string{"9", "999", "9999", "999999", "99999999", "999999999"} {
		t.Run(pin, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			pinPeople(t, ts)
			registerProbe(ts)
			wall := ts.AsDevice(t)

			at := apitest.WantProblem(t, pinSignIn(t, wall, pin), http.StatusUnauthorized)
			if at != "Wrong PIN. 4 tries left." {
				t.Errorf("at sign-in: %q", at)
			}
			write := apitest.Do(t, withPIN(wall, pin), http.MethodPost, "/api/v1/pin-probe", nil)
			if on := apitest.WantProblem(t, write, http.StatusUnauthorized); on != "Wrong PIN. 3 tries left." {
				t.Errorf("on a write: %q", on)
			}
		})
	}
}
