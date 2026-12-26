package movies_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// failedFilm is the film the stand-in could not get after a sync.
const failedFilm = 1009

func failedStand(t *testing.T) (*apitest.Env, *stand) {
	t.Helper()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	syncSeerr(t, env)
	return env, seer
}

func retry(t *testing.T, c *apitest.Client, id int) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, filmPath(id, "/retry"), nil)
}

func TestAParentAsksSeerrAgain(t *testing.T) {
	t.Parallel()
	env, seer := failedStand(t)
	parent := env.AsParentWithPIN(t)
	if n := len(failedNotices(t, env.AsParent(t))); n != 1 {
		t.Fatalf("%d failed notices before", n)
	}
	resp := retry(t, parent, failedFilm)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.FilmDetail](t, resp)
	if got.State != "coming" || deref(got.SeerrStatus) != "approved" || got.CanRetry {
		t.Errorf("after retry: state %q, status %q, canRetry %v", got.State, deref(got.SeerrStatus), got.CanRetry)
	}
	if n := seer.count("answer"); n != 1 {
		t.Errorf("%d calls to Seerr", n)
	}
	if n := len(failedNotices(t, env.AsParent(t))); n != 0 {
		t.Errorf("%d failed notices after", n)
	}
	env.Clock.Advance(5 * time.Minute)
	syncSeerr(t, env)
	if n := len(failedNotices(t, env.AsParent(t))); n != 0 {
		t.Errorf("%d failed notices after the next sync", n)
	}
}

func TestWhoMayRetry(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		as     func(*apitest.Env) *apitest.Client
		status int
	}{
		{"a parent signed in without the PIN", func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusOK},
		{"a kid", func(e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, http.StatusForbidden},
		{"a bare wall", func(e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.StatusForbidden},
		{"a service token that writes", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, http.StatusForbidden},
		{"a service token with admin", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }, http.StatusForbidden},
		{"nobody enrolled", func(e *apitest.Env) *apitest.Client { return e.Anonymous() }, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, seer := failedStand(t)
			apitest.WantStatus(t, retry(t, tc.as(env), failedFilm), tc.status)
			calls := seer.count("answer")
			if tc.status == http.StatusOK && calls != 1 || tc.status != http.StatusOK && calls != 0 {
				t.Errorf("%d calls to Seerr", calls)
			}
		})
	}
}

func TestCanRetry(t *testing.T) {
	t.Parallel()
	env, _ := failedStand(t)
	for _, tc := range []struct {
		name string
		as   *apitest.Client
		id   int
		want bool
	}{
		{"a parent, the failed film", env.AsParent(t), failedFilm, true},
		{"a parent, a film on its way", env.AsParent(t), 1010, false},
		{"a kid, the failed film", env.AsPerson(t, env.Person(t, "Fi").ID), failedFilm, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := readFilm(t, tc.as, tc.id).CanRetry; got != tc.want {
				t.Errorf("canRetry %v", got)
			}
		})
	}
}

func TestRetryOnAFilmThatHasNotFailedMakesNoCall(t *testing.T) {
	t.Parallel()
	env, seer := failedStand(t)
	resp := retry(t, env.AsParentWithPIN(t), 1010)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.FilmDetail](t, resp); got.State != "coming" {
		t.Errorf("the film is %q", got.State)
	}
	if n := seer.count("answer"); n != 0 {
		t.Errorf("%d calls to Seerr", n)
	}
}

func TestRetrySeerrRefuses(t *testing.T) {
	t.Parallel()
	env, seer := failedStand(t)
	seer.mu.Lock()
	seer.answerStatus = http.StatusForbidden
	seer.mu.Unlock()
	parent := env.AsParentWithPIN(t)
	apitest.WantStatus(t, retry(t, parent, failedFilm), http.StatusConflict)
	if read := readFilm(t, env.AsParent(t), failedFilm); deref(read.SeerrStatus) != "failed" || !read.CanRetry {
		t.Errorf("after a refusal: status %q, canRetry %v", deref(read.SeerrStatus), read.CanRetry)
	}
	if n := len(failedNotices(t, env.AsParent(t))); n != 1 {
		t.Errorf("%d failed notices", n)
	}
}

func TestRetryIsLimitedToSixAMinute(t *testing.T) {
	t.Parallel()
	env, _ := failedStand(t)
	parent := env.AsParentWithPIN(t)
	for i := range 6 {
		if resp := retry(t, parent, 1010); resp.StatusCode != http.StatusOK {
			t.Fatalf("retry %d: %d", i+1, resp.StatusCode)
		}
	}
	apitest.WantStatus(t, retry(t, parent, 1010), http.StatusTooManyRequests)
	env.Clock.Advance(time.Minute)
	apitest.WantStatus(t, retry(t, parent, 1010), http.StatusOK)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
