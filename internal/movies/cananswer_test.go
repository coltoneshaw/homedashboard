package movies_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// canAnswerReaders is every kind of reader a film is sent to, with whether a
// screen may offer them Yes and Not this one.
var canAnswerReaders = []struct {
	name string
	as   func(*testing.T, *apitest.Env) *apitest.Client
	want bool
}{
	{"a parent signed in by PIN", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, true},
	{"a bare wall", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, true},
	{"a kid", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, false},
	{"a service token that writes", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, false},
	{"a service token with admin", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }, false},
}

const (
	waitingTitle = "The Princess Bride"
	comingFilm   = 1010
)

func TestCanAnswerOnEveryRouteThatSendsAFilm(t *testing.T) {
	t.Parallel()
	for _, tc := range canAnswerReaders {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, _ := waitingAsk(t)
			c := tc.as(t, env)
			check := func(route string, f wire.Film, waiting bool) {
				t.Helper()
				if want := tc.want && waiting; f.CanAnswer != want {
					t.Errorf("%s: film %d (%s) canAnswer is %v, want %v", route, f.ID, f.State, f.CanAnswer, want)
				}
			}
			check("detail, waiting", readFilm(t, c, askable).Film, true)
			check("detail, coming", readFilm(t, c, comingFilm).Film, false)
			for _, f := range readShelf(t, c, "").Films {
				check("shelf new", f, f.State == "waiting")
			}
			for _, f := range find(t, c, waitingTitle, http.StatusOK).Films {
				check("search", f, f.State == "waiting")
			}
			seen := false
			resp := apitest.Do(t, c, http.MethodGet, "/api/v1/movies/films?shelf=waiting&limit=100", nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			for _, f := range apitest.Decode[wire.FilmList](t, resp).Films {
				seen = seen || f.ID == askable
				check("shelf waiting", f, true)
			}
			if !seen {
				t.Errorf("the waiting shelf does not hold the film")
			}
		})
	}
}

func TestCanAnswerInTheAnswersOfAskYesAndNo(t *testing.T) {
	t.Parallel()
	t.Run("ask, as the kid who asks", func(t *testing.T) {
		t.Parallel()
		seer := newStand(t)
		env := asking(t, seer)
		syncSeerr(t, env)
		got := ask(t, env.AsPerson(t, env.Person(t, "Fi").ID), askable)
		if got.State != "waiting" || got.CanAnswer {
			t.Errorf("a kid's ask: state %s, canAnswer %v", got.State, got.CanAnswer)
		}
	})
	t.Run("ask, as a bare wall", func(t *testing.T) {
		t.Parallel()
		seer := newStand(t)
		env := asking(t, seer)
		syncSeerr(t, env)
		got := ask(t, env.AsDevice(t), askable)
		if got.State != "waiting" || !got.CanAnswer {
			t.Errorf("a bare wall's ask: state %s, canAnswer %v", got.State, got.CanAnswer)
		}
	})
	for _, verb := range []string{"yes", "no"} {
		t.Run(verb+" leaves a film that no longer waits", func(t *testing.T) {
			t.Parallel()
			env, _ := waitingAsk(t)
			if got := answered(t, env.AsParentWithPIN(t), askable, verb); got.State == "waiting" || got.CanAnswer {
				t.Errorf("after %s: state %s, canAnswer %v", verb, got.State, got.CanAnswer)
			}
		})
	}
}

// TestCanAnswerIsNeverTrueWhereYesIsFlatlyRefused holds the flag to what the
// route answers without a PIN: success or parent_needed may be offered, a
// flat 403 never. A kid signed in by PIN is asked for a parent too, but is
// not offered the button.
func TestCanAnswerIsNeverTrueWhereYesIsFlatlyRefused(t *testing.T) {
	t.Parallel()
	for _, tc := range canAnswerReaders {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, _ := waitingAsk(t)
			c := tc.as(t, env)
			offered := readFilm(t, c, askable).CanAnswer
			resp := answer(t, c, askable, "yes")
			status := resp.StatusCode
			steps := status == http.StatusOK
			if status == http.StatusForbidden {
				steps = apitest.Decode[map[string]any](t, resp)["type"] == "parent_needed"
			}
			if offered && !steps {
				t.Errorf("canAnswer is true but yes without a PIN answers %d flatly", status)
			}
			if offered != tc.want {
				t.Errorf("canAnswer is %v, want %v", offered, tc.want)
			}
		})
	}
}
