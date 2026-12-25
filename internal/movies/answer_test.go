package movies_test

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/movies"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// seerrOwn is a call to the stand-in with its key, as another Seerr user's
// admin would make it: a parent answering in Seerr itself.
func seerrOwn(t *testing.T, seer *stand, method, path string) int {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, seer.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Api-Key", seerr.APIKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}

func answerPath(id int, verb string) string { return filmPath(id, "/"+verb) }

// answer says yes or no as the client and returns the response.
func answer(t *testing.T, c *apitest.Client, id int, verb string) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, answerPath(id, verb), nil)
}

func answered(t *testing.T, c *apitest.Client, id int, verb string) wire.FilmDetail {
	t.Helper()
	resp := answer(t, c, id, verb)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.FilmDetail](t, resp)
}

// waitingAsk is an env where a kid asked for a film, so it waits, and the
// stand-in has the request (the first it files is number 7).
func waitingAsk(t *testing.T) (*apitest.Env, *stand) {
	t.Helper()
	return waitingAskWith(t)
}

// waitingAskWith is waitingAsk with options for the server it starts.
func waitingAskWith(t *testing.T, opts ...apitest.Option) (*apitest.Env, *stand) {
	t.Helper()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey, opts...)
	pick(t, env, seer.URL, grownUpsUser, kidsUser)
	syncSeerr(t, env)
	ask(t, env.AsPerson(t, env.Person(t, "Fi").ID), askable)
	return env, seer
}

func TestAYesOrNoAnswersTheRequestInSeerrAtOnce(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ verb, state, status string }{
		{"yes", "coming", "approved"},
		{"no", "declined", "declined"},
	} {
		t.Run(tc.verb, func(t *testing.T) {
			t.Parallel()
			env, seer := waitingAsk(t)
			if n := len(waitingNotices(t, env.AsParent(t))); n != 1 {
				t.Fatalf("%d waiting notices before", n)
			}
			parent := env.AsParentWithPIN(t)
			got := answered(t, parent, askable, tc.verb)
			if got.State != tc.state || got.SeerrStatus == nil || *got.SeerrStatus != tc.status {
				t.Fatalf("answer: %+v", got.Film)
			}
			if got.AskedBy == nil || *got.AskedBy != env.Person(t, "Fi").ID {
				t.Errorf("who asked is lost: %v", got.AskedBy)
			}
			if n := seer.count("answer"); n != 1 {
				t.Errorf("%d answers made to Seerr", n)
			}
			// Before any Sync, every reader sees it, and Seerr says the same.
			for who, c := range map[string]*apitest.Client{"parent": env.AsParent(t), "wall": env.AsDevice(t)} {
				if read := readFilm(t, c, askable); read.State != tc.state {
					t.Errorf("%s reads %q", who, read.State)
				}
			}
			if n := len(waitingNotices(t, env.AsParent(t))); n != 0 {
				t.Errorf("%d waiting notices after", n)
			}
			syncSeerr(t, env)
			if read := readFilm(t, env.AsParent(t), askable); read.State != tc.state {
				t.Errorf("after the Sync it reads %q", read.State)
			}
			// Saying it again answers the film and calls nothing.
			again := answered(t, parent, askable, tc.verb)
			if again.State != tc.state || seer.count("answer") != 1 {
				t.Errorf("again: %q after %d answers", again.State, seer.count("answer"))
			}
		})
	}
}

// Who may say yes or no: a parent signed in by PIN or with the PIN on the
// write. A kid, a bare wall and a token of any scope may not.
func TestWhoMayAnswer(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		as     func(*apitest.Env) *apitest.Client
		status int
	}{
		{"a parent with the PIN", func(e *apitest.Env) *apitest.Client { return e.AsParentWithPIN(t) }, http.StatusOK},
		// Their PIN session is the PIN behind it (kit.PINSuffices).
		{"a parent signed in without the PIN", func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusOK},
		{"a kid", func(e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, http.StatusForbidden},
		{"a bare wall", func(e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.StatusForbidden},
		{"a service token that writes", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, http.StatusForbidden},
		{"a service token with admin", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }, http.StatusForbidden},
		{"nobody enrolled", func(e *apitest.Env) *apitest.Client { return e.Anonymous() }, http.StatusUnauthorized},
	} {
		for _, verb := range []string{"yes", "no"} {
			t.Run(tc.name+" says "+verb, func(t *testing.T) {
				t.Parallel()
				env, seer := waitingAsk(t)
				resp := answer(t, tc.as(env), askable, verb)
				apitest.WantStatus(t, resp, tc.status)
				calls := seer.count("answer")
				if tc.status == http.StatusOK && calls != 1 || tc.status != http.StatusOK && calls != 0 {
					t.Errorf("%d answers made to Seerr", calls)
				}
				if tc.status != http.StatusOK {
					if read := readFilm(t, env.AsParent(t), askable); read.State != "waiting" {
						t.Errorf("the film is %q", read.State)
					}
				}
			})
		}
	}
	t.Run("a bare wall without the PIN is asked for it", func(t *testing.T) {
		t.Parallel()
		env, _ := waitingAsk(t)
		resp := answer(t, env.AsDevice(t), askable, "yes")
		apitest.WantStatus(t, resp, http.StatusForbidden)
		if p := apitest.Decode[map[string]any](t, resp); p["type"] != "parent_needed" {
			t.Errorf("answer: %v", p)
		}
	})
}

func TestAFilmThatDoesNotWaitIsAnsweredWithNoCall(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		id    int
		state string
	}{
		{"a film nobody asked for", askable, "available"},
		{"a film already on its way", 1010, "coming"},
		{"a film at home", 1011, "home"},
		{"a declined film", 1006, "declined"},
	} {
		for _, verb := range []string{"yes", "no"} {
			t.Run(tc.name+" says "+verb, func(t *testing.T) {
				t.Parallel()
				seer := newStand(t)
				env := asking(t, seer)
				syncSeerr(t, env)
				got := answered(t, env.AsParentWithPIN(t), tc.id, verb)
				if got.State != tc.state || seer.count("answer") != 0 {
					t.Errorf("state %q after %d answers", got.State, seer.count("answer"))
				}
			})
		}
	}
	t.Run("a film nobody knows", func(t *testing.T) {
		t.Parallel()
		env := asking(t, newStand(t))
		apitest.WantStatus(t, answer(t, env.AsParentWithPIN(t), 4242, "yes"), http.StatusNotFound)
	})
}

func TestARequestFiledInSeerrItselfCanBeAnswered(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := asking(t, seer)
	syncSeerr(t, env)
	// 1008 is a request the stand-in held before anyone here asked.
	if read := readFilm(t, env.AsParent(t), 1008); read.State != "waiting" {
		t.Fatalf("film 1008 is %q", read.State)
	}
	got := answered(t, env.AsParentWithPIN(t), 1008, "yes")
	if got.State != "coming" || seer.count("answer") != 1 {
		t.Errorf("state %q after %d answers", got.State, seer.count("answer"))
	}
}

func TestARequestAnsweredInSeerrFirstIsReadNotRefused(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, theirs, verb, state string
		gone                      bool
	}{
		{"declined there, yes here", "decline", "yes", "declined", false},
		{"approved there, no here", "approve", "no", "coming", false},
		{"approved there, yes here", "approve", "yes", "coming", false},
		{"gone there", "", "yes", "available", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, seer := waitingAsk(t)
			switch {
			case tc.gone:
				seer.mu.Lock()
				seer.answerStatus, seer.requestGone = http.StatusNotFound, true
				seer.mu.Unlock()
			default:
				if st := seerrOwn(t, seer, http.MethodPost, "/api/v1/request/7/"+tc.theirs); st != http.StatusOK {
					t.Fatalf("answering in Seerr: %d", st)
				}
			}
			// Our mirror still says waiting: the Sync has not run.
			got := answered(t, env.AsParentWithPIN(t), askable, tc.verb)
			if got.State != tc.state {
				t.Errorf("state %q, want %q", got.State, tc.state)
			}
			if read := readFilm(t, env.AsParent(t), askable); read.State != tc.state {
				t.Errorf("read back %q", read.State)
			}
			if n := len(waitingNotices(t, env.AsParent(t))); n != 0 {
				t.Errorf("%d waiting notices left", n)
			}
		})
	}
}

func TestAnAnswerSeerrDoesNotTakeChangesNothing(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		set    func(*stand)
		status int
		said   string
	}{
		{"Seerr is down", func(s *stand) { s.down = true }, http.StatusBadGateway, "The outside service did not answer. Try again in a moment."},
		{"Seerr errors", func(s *stand) { s.answerStatus = http.StatusInternalServerError }, http.StatusBadGateway, "The outside service did not answer. Try again in a moment."},
		{"the key may not manage requests", func(s *stand) { s.answerStatus = http.StatusForbidden }, http.StatusConflict, "Seerr would not take the answer. A parent checks the connection in Admin."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, seer := waitingAsk(t)
			seer.mu.Lock()
			tc.set(seer)
			seer.mu.Unlock()
			resp := answer(t, env.AsParentWithPIN(t), askable, "yes")
			apitest.WantStatus(t, resp, tc.status)
			if body := string(readBody(t, resp)); !strings.Contains(body, tc.said) || strings.Contains(body, seerr.APIKey) {
				t.Errorf("body: %s", body)
			}
			seer.mu.Lock()
			seer.down, seer.answerStatus = false, 0
			seer.mu.Unlock()
			if read := readFilm(t, env.AsParent(t), askable); read.State != "waiting" {
				t.Errorf("the film is %q", read.State)
			}
			if n := len(waitingNotices(t, env.AsParent(t))); n != 1 {
				t.Errorf("%d waiting notices", n)
			}
		})
	}
}

func TestADeclinedFilmCanBeAskedForAgain(t *testing.T) {
	t.Parallel()
	env, seer := waitingAsk(t)
	parent := env.AsParentWithPIN(t)
	if got := answered(t, parent, askable, "no"); got.State != "declined" {
		t.Fatalf("after no: %q", got.State)
	}
	// Declined films show on no shelf, and a kid may ask again.
	fi := env.AsPerson(t, env.Person(t, "Fi").ID)
	got := ask(t, fi, askable)
	if got.State != "waiting" || got.SeerrStatus == nil || *got.SeerrStatus != "pendingApproval" {
		t.Fatalf("asking again: %+v", got.Film)
	}
	if n := len(waitingNotices(t, env.AsParent(t))); n != 1 {
		t.Errorf("%d waiting notices", n)
	}
	// The Sync keeps the new request, not the old declined one.
	syncSeerr(t, env)
	if read := readFilm(t, env.AsParent(t), askable); read.State != "waiting" {
		t.Errorf("after the Sync: %q", read.State)
	}
	// And the new request is the one answered.
	if got := answered(t, parent, askable, "yes"); got.State != "coming" {
		t.Errorf("after yes: %q", got.State)
	}
	if f := filed(seer); !slices.Equal(f, []string{kidsUser, kidsUser}) {
		t.Errorf("filed as %v", f)
	}
	if n := seer.count("answer"); n != 2 {
		t.Errorf("%d answers", n)
	}
}

func TestTwoAnswersAtOnceMakeOneCall(t *testing.T) {
	t.Parallel()
	env, seer := waitingAsk(t)
	seer.mu.Lock()
	seer.answerDelay = 150 * time.Millisecond
	seer.mu.Unlock()
	verbs := []string{"yes", "no", "yes", "no", "yes", "no"}
	got := make([]wire.FilmDetail, len(verbs))
	clients := make([]*apitest.Client, len(verbs))
	for i := range clients {
		clients[i] = env.AsParentWithPIN(t)
	}
	var wg sync.WaitGroup
	for i, verb := range verbs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := answer(t, clients[i], askable, verb)
			if resp.StatusCode != http.StatusOK {
				t.Errorf("%s answered %d", verb, resp.StatusCode)
				_ = resp.Body.Close()
				return
			}
			got[i] = apitest.Decode[wire.FilmDetail](t, resp)
		}()
	}
	wg.Wait()
	if n := seer.count("answer"); n != 1 {
		t.Fatalf("%d answers made to Seerr", n)
	}
	final := readFilm(t, env.AsParent(t), askable).State
	if final != "coming" && final != "declined" {
		t.Fatalf("the film is %q", final)
	}
	for i, g := range got {
		if g.State != final {
			t.Errorf("answer %d (%s) said %q, the film is %q", i, verbs[i], g.State, final)
		}
	}
}

func TestAStoredRequestIdThatNowBelongsToAnotherFilmIsDroppedNotAnswered(t *testing.T) {
	t.Parallel()
	env, seer := waitingAsk(t)
	// Another film's request is pending too: it is number 8.
	ask(t, env.AsPerson(t, env.Person(t, "Fi").ID), 1201)
	// Seerr was reset and numbered again: our id for askable now names the
	// other film's request.
	if err := store.Exec(t.Context(), env.DB, "point at another film's request",
		`UPDATE movie_seerr_films SET seerr_request = 8 WHERE tmdb_key = $1`, askable); err != nil {
		t.Fatal(err)
	}
	got := answered(t, env.AsParentWithPIN(t), askable, "yes")
	if got.State == "coming" || got.State == "declined" {
		t.Errorf("the film answered %q on another film's request", got.State)
	}
	if n := seer.count("answer"); n != 0 {
		t.Errorf("%d answers made to Seerr", n)
	}
	// The other film's request is untouched, and still ours to answer.
	if st := seerrOwn(t, seer, http.MethodPost, "/api/v1/request/8/approve"); st != http.StatusOK {
		t.Errorf("the other film's request was not pending any more: %d", st)
	}
	// Seerr still has our film's own request, number 7, waiting.
	syncSeerr(t, env)
	if read := readFilm(t, env.AsParent(t), askable); read.State != "waiting" {
		t.Errorf("after the Sync: %q", read.State)
	}
	if got := answered(t, env.AsParentWithPIN(t), askable, "yes"); got.State != "coming" {
		t.Errorf("after yes: %q", got.State)
	}
}

func TestASyncThatReadBeforeAnAnswerDoesNotPutTheFilmBackToWaiting(t *testing.T) {
	t.Parallel()
	for _, verb := range []string{"yes", "no"} {
		t.Run(verb, func(t *testing.T) {
			t.Parallel()
			env, seer := waitingAsk(t)
			read, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			seer.set(func(s *stand) {
				s.mirrorEdit = func(path string, _ map[string]any) {
					if !strings.HasSuffix(path, "/request") {
						return
					}
					// The request list is read, and still says waiting. Hold it.
					once.Do(func() {
						close(read)
						<-release
					})
				}
			})
			done := make(chan struct{})
			go func() {
				defer close(done)
				syncSeerr(t, env)
			}()
			<-read
			want := map[string]string{"yes": "coming", "no": "declined"}[verb]
			if got := answered(t, env.AsParentWithPIN(t), askable, verb); got.State != want {
				t.Fatalf("answer: %q", got.State)
			}
			close(release)
			<-done
			if got := readFilm(t, env.AsParent(t), askable); got.State != want {
				t.Errorf("after the late Sync the film is %q, want %q", got.State, want)
			}
			if n := len(waitingNotices(t, env.AsParent(t))); n != 0 {
				t.Errorf("%d waiting notices", n)
			}
		})
	}
}

func TestAnInactivePersonIsNeverNamedAsWhoAsked(t *testing.T) {
	t.Parallel()
	env := fridayWorld(t)
	fi := env.Person(t, "Fi").ID
	ctx := t.Context()
	if err := store.Exec(ctx, env.DB, "add an ask", `INSERT INTO movie_asks (tmdb_key, person_id, asked_at) VALUES ($1, $2, $3)`, int64(fToyStory), fi, apitest.Now); err != nil {
		t.Fatal(err)
	}
	if got := readFilm(t, env.AsParent(t), fToyStory); got.AskedBy == nil || *got.AskedBy != fi {
		t.Fatalf("before: asked by %v, want %d", got.AskedBy, fi)
	}
	if err := store.Exec(ctx, env.DB, "make inactive", `UPDATE people SET active = false WHERE id = $1`, fi); err != nil {
		t.Fatal(err)
	}
	if got := readFilm(t, env.AsParent(t), fToyStory); got.AskedBy != nil {
		t.Errorf("an inactive person is named: %d", *got.AskedBy)
	}
}

// Two parents on two copies of the server answer one film at the same moment,
// in every pairing of yes and no: one call reaches Seerr, and both are told
// what Seerr has, which is the first answer's.
func TestTwoCopiesAnswerOneFilmWithOneCall(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ a, b, state string }{
		{"yes", "yes", "coming"},
		{"no", "no", "declined"},
		{"yes", "no", ""},
	} {
		t.Run(tc.a+" and "+tc.b, func(t *testing.T) {
			t.Parallel()
			env, seer := waitingAsk(t)
			seer.set(func(s *stand) { s.answerDelay = 100 * time.Millisecond })
			twin := env.Twin(t)
			clients := []*apitest.Client{env.AsParentWithPIN(t), twin.AsParentWithPIN(t)}
			verbs := []string{tc.a, tc.b}
			got := make([]wire.FilmDetail, len(clients))
			var wg sync.WaitGroup
			for i, c := range clients {
				wg.Add(1)
				go func() {
					defer wg.Done()
					resp := answer(t, c, askable, verbs[i])
					apitest.WantStatus(t, resp, http.StatusOK)
					got[i] = apitest.Decode[wire.FilmDetail](t, resp)
				}()
			}
			wg.Wait()
			if n := seer.count("answer"); n != 1 {
				t.Errorf("%d answers made to Seerr", n)
			}
			if got[0].State != got[1].State || got[0].State != "coming" && got[0].State != "declined" {
				t.Errorf("the copies say %q and %q", got[0].State, got[1].State)
			}
			if tc.state != "" && got[0].State != tc.state {
				t.Errorf("both said %q: the film is %q, want %q", tc.a, got[0].State, tc.state)
			}
		})
	}
}

// A tap that cannot get the film's turn in time is told so with a sentence
// (409), and nothing is called. The wait is the service's own, set short here:
// the test does not sit out the five seconds a household gets.
func TestAnAnswerThatCannotGetTheTurnIsToldItIsBusy(t *testing.T) {
	t.Parallel()
	env, seer := waitingAskWith(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		return []modules.Module{{
			ID: "movies", Name: "Movies", About: "What to watch on family night.",
			Services: []any{movies.New(deps.For("movies"), movies.WithTurnWait(100*time.Millisecond))},
		}}
	}))
	holder, err := env.DB.Session(t.Context(), "test-holder")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { holder.Close(context.WithoutCancel(t.Context())) })
	if got, err := holder.TryLock(t.Context(), store.LockMovieAnswer(askable)); err != nil || !got {
		t.Fatalf("hold the film's turn: %v, %v", got, err)
	}
	resp := answer(t, env.AsParentWithPIN(t), askable, "yes")
	apitest.WantStatus(t, resp, http.StatusConflict)
	if p := apitest.Decode[map[string]any](t, resp); p["detail"] != "Another answer for this film is still going. Try again in a moment." {
		t.Errorf("the sentence: %v", p)
	}
	if n := seer.count("answer"); n != 0 {
		t.Errorf("%d answers made while the turn was held", n)
	}
	if read := readFilm(t, env.AsParent(t), askable); read.State != "waiting" {
		t.Errorf("the film is %q", read.State)
	}
}

// The other order: the swap holds the rows and replaces them, and an answer
// that starts then waits for it, finds its row gone, and writes again on the
// one the swap put. The swap is played by the test, so the order is exact.
func TestAnAnswerThatStartsDuringASwapIsWrittenOnTheNewRow(t *testing.T) {
	t.Parallel()
	env, seer := waitingAsk(t)
	ctx := t.Context()
	locked, finish, swapped := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		swapped <- env.DB.InTx(ctx, func(tx store.Tx) error {
			if err := store.Exec(ctx, tx, "lock the rows", `SELECT 1 FROM movie_seerr_films FOR UPDATE`); err != nil {
				return err
			}
			close(locked)
			<-finish
			// What a swap does: the rows go and come back as Seerr last said.
			if err := store.Exec(ctx, tx, "clear the rows", `DELETE FROM movie_seerr_films WHERE tmdb_key = $1`, askable); err != nil {
				return err
			}
			return store.Exec(ctx, tx, "put the rows back", `
INSERT INTO movie_seerr_films (tmdb_key, state, seerr_status, position, seerr_request)
VALUES ($1, 'waiting', 'pendingApproval', 0, 7)`, askable)
		})
	}()
	<-locked
	answered := make(chan wire.FilmDetail, 1)
	go func() {
		resp := answer(t, env.AsParentWithPIN(t), askable, "yes")
		apitest.WantStatus(t, resp, http.StatusOK)
		answered <- apitest.Decode[wire.FilmDetail](t, resp)
	}()
	waitForLockWait(t, env)
	close(finish)
	if err := <-swapped; err != nil {
		t.Fatal(err)
	}
	if got := <-answered; got.State != "coming" {
		t.Errorf("the parent was told %q", got.State)
	}
	if read := readFilm(t, env.AsParent(t), askable); read.State != "coming" {
		t.Errorf("the next read says %q: the answer was lost to the swap", read.State)
	}
	if n := seer.count("answer"); n != 1 {
		t.Errorf("%d answers made to Seerr", n)
	}
}

// waitForLockWait returns once Postgres shows a query waiting on a lock, in
// real time.
func waitForLockWait(t *testing.T, env *apitest.Env) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		n, err := store.QueryOne(t.Context(), env.DB, "count blocked queries", store.Value[int],
			`SELECT count(*) FROM pg_stat_activity WHERE wait_event_type = 'Lock' AND datname = current_database()`)
		if err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("nothing ever waited on a lock")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// With every slot of a copy taken, the next answer is refused as busy at once
// and calls nothing; the answers in flight finish; and a slot is free after.
func TestTheNinthAnswerAtOnceIsRefusedAsBusy(t *testing.T) {
	t.Parallel()
	env, seer := waitingAsk(t)
	// The call to Seerr is held on a gate this test opens, after the ninth has
	// been answered: the eight cannot finish early, whatever the load.
	gate := make(chan struct{})
	var open sync.Once
	release := func() { open.Do(func() { close(gate) }) }
	t.Cleanup(release)
	seer.set(func(s *stand) { s.answerGate = gate })
	const slots = 8
	clients := make([]*apitest.Client, slots+1)
	for i := range clients {
		clients[i] = env.AsParentWithPIN(t)
	}
	var wg sync.WaitGroup
	for _, c := range clients[:slots] {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := answer(t, c, askable, "yes")
			if resp.StatusCode != http.StatusOK {
				b, _ := io.ReadAll(resp.Body)
				t.Errorf("an answer in flight got %d: %s", resp.StatusCode, b)
			}
			_ = resp.Body.Close()
		}()
	}
	// Every slot holds a connection of its own once it is taken.
	waitForAnswerConnections(t, env, slots)
	resp := answer(t, clients[slots], askable, "yes")
	apitest.WantStatus(t, resp, http.StatusConflict)
	if p := apitest.Decode[map[string]any](t, resp); p["detail"] != "Another answer for this film is still going. Try again in a moment." {
		t.Errorf("the ninth was told %v", p)
	}
	release()
	wg.Wait()
	if n := seer.count("answer"); n != 1 {
		t.Errorf("%d answers made to Seerr", n)
	}
	// The slots are free again.
	if got := answered(t, env.AsParentWithPIN(t), askable, "yes"); got.State != "coming" {
		t.Errorf("after the rush: %q", got.State)
	}
}

// waitForAnswerConnections waits until n answers are in flight: each holds a
// connection of its own, outside the pool, once its slot is taken.
func waitForAnswerConnections(t *testing.T, env *apitest.Env, n int) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		got, err := store.QueryOne(t.Context(), env.DB, "count answer connections", store.Value[int],
			`SELECT count(*) FROM pg_stat_activity WHERE application_name = 'homedashboard-movies-answer' AND datname = current_database()`)
		if err != nil {
			t.Fatal(err)
		}
		if got >= n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("only %d answers in flight, want %d", got, n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Many taps at once never pin the pool: every one is answered, and the rest
// of the server answers while they wait.
func TestManyTapsAtOnceLeaveThePoolFree(t *testing.T) {
	t.Parallel()
	env, seer := waitingAsk(t)
	gate := make(chan struct{})
	var open sync.Once
	release := func() { open.Do(func() { close(gate) }) }
	t.Cleanup(release)
	seer.set(func(s *stand) { s.answerGate = gate })
	var wg sync.WaitGroup
	clients := make([]*apitest.Client, 8)
	for i := range clients {
		clients[i] = env.AsParentWithPIN(t)
	}
	for _, c := range clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := answer(t, c, askable, "yes")
			if resp.StatusCode != http.StatusOK {
				t.Errorf("a tap answered %d", resp.StatusCode)
			}
			_ = resp.Body.Close()
		}()
	}
	// Wait until the taps are all in flight, each on a connection of its own,
	// and read while they are held: the rest of the server still answers.
	waitForAnswerConnections(t, env, len(clients))
	if read := readFilm(t, env.AsDevice(t), askable); read.ID == 0 {
		t.Error("a read while the taps wait")
	}
	release()
	wg.Wait()
	if n := seer.count("answer"); n != 1 {
		t.Errorf("%d answers made to Seerr", n)
	}
}

// Seerr acts on an answer and the call is cut before it says so. The parent
// is told we cannot tell, nothing is changed here, and the next tap (or the
// next Sync) finds Seerr has it and puts the film right with no second call.
func TestAnAnswerSeerrTookThatNeverCameBackIsPutRightLater(t *testing.T) {
	t.Parallel()
	for _, next := range []string{"a tap", "a Sync"} {
		t.Run(next, func(t *testing.T) {
			t.Parallel()
			env, seer := waitingAsk(t)
			seer.set(func(s *stand) { s.answerThenDrop = true })
			resp := answer(t, env.AsParentWithPIN(t), askable, "yes")
			apitest.WantStatus(t, resp, http.StatusConflict)
			if p := apitest.Decode[map[string]any](t, resp); p["detail"] != "We could not tell if Seerr took the answer. Check again in a moment." {
				t.Errorf("the sentence: %v", p)
			}
			if read := readFilm(t, env.AsParent(t), askable); read.State != "waiting" {
				t.Fatalf("our row after the lost answer: %q, want waiting (nothing changed here)", read.State)
			}
			seer.set(func(s *stand) { s.answerThenDrop = false })
			if next == "a Sync" {
				syncSeerr(t, env)
			} else if got := answered(t, env.AsParentWithPIN(t), askable, "yes"); got.State != "coming" {
				t.Fatalf("the next tap says %q", got.State)
			}
			if read := readFilm(t, env.AsParent(t), askable); read.State != "coming" {
				t.Errorf("after %s the film is %q, want coming", next, read.State)
			}
			if n := seer.count("answer"); n != 1 {
				t.Errorf("%d answers made to Seerr", n)
			}
		})
	}
}

// An answer in flight, between writing its row and committing, and a Sync
// that read Seerr before it: the swap waits for the answer, and the answer
// is not lost to the older read. It waits for Postgres to say the swap is
// blocked, in real time.
func TestASwapWaitsForAnAnswerInFlightAndKeepsIt(t *testing.T) {
	t.Parallel()
	env, seer := waitingAsk(t)
	// The Sync reads Seerr's request list, which still says waiting, and is
	// held there while the answer is made.
	read, hold := make(chan struct{}), make(chan struct{})
	var once sync.Once
	seer.set(func(s *stand) {
		s.mirrorEdit = func(path string, _ map[string]any) {
			if strings.HasSuffix(path, "/request") {
				once.Do(func() {
					close(read)
					<-hold
				})
			}
		}
	})
	synced := make(chan struct{})
	go func() {
		defer close(synced)
		syncSeerr(t, env)
	}()
	<-read
	ready, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		done <- env.DB.InTx(t.Context(), func(tx store.Tx) error {
			if err := store.Exec(t.Context(), tx, "answer the film", `UPDATE movie_seerr_films SET state = 'coming', seerr_status = 'approved' WHERE tmdb_key = $1`, askable); err != nil {
				return err
			}
			if err := store.Exec(t.Context(), tx, "number the answer", `INSERT INTO movie_answered (tmdb_key, number) VALUES ($1, nextval('movie_answers_seq')) ON CONFLICT (tmdb_key) DO UPDATE SET number = EXCLUDED.number`, askable); err != nil {
				return err
			}
			close(ready)
			<-release
			return nil
		})
	}()
	<-ready
	close(hold) // the Sync goes on to its swap, with the answer uncommitted
	deadline := time.Now().Add(15 * time.Second)
	for {
		n, err := store.QueryOne(t.Context(), env.DB, "count blocked queries", store.Value[int],
			`SELECT count(*) FROM pg_stat_activity WHERE wait_event_type = 'Lock' AND datname = current_database()`)
		if err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the Sync never waited for the answer in flight")
		}
		time.Sleep(20 * time.Millisecond)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	<-synced
	if read := readFilm(t, env.AsParent(t), askable); read.State != "coming" {
		t.Errorf("after the Sync the film is %q, want the answer kept (coming)", read.State)
	}
}

// A Sync on one copy that read Seerr before an answer made on the other copy
// does not put the film back to waiting. The order is a counter in Postgres,
// so the clock plays no part: it is moved a week back and forth around the
// answer, and the result is the same. (The twin shares the test clock, so two
// copies' clocks cannot be set apart here; no code of this path reads one.)
func TestASyncOnOneCopyKeepsAnAnswerMadeOnTheOther(t *testing.T) {
	t.Parallel()
	env, seer := waitingAsk(t)
	twin := env.Twin(t)
	read, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	seer.set(func(s *stand) {
		s.mirrorEdit = func(path string, _ map[string]any) {
			if !strings.HasSuffix(path, "/request") {
				return
			}
			once.Do(func() {
				close(read)
				<-release
			})
		}
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		syncSeerr(t, env)
	}()
	<-read
	env.Clock.Advance(7 * 24 * time.Hour)
	if got := answered(t, twin.AsParentWithPIN(t), askable, "yes"); got.State != "coming" {
		t.Fatalf("answer: %q", got.State)
	}
	env.Clock.Advance(-7 * 24 * time.Hour)
	close(release)
	<-done
	if got := readFilm(t, env.AsParent(t), askable); got.State != "coming" {
		t.Errorf("after the Sync on the other copy the film is %q", got.State)
	}
}

// An answer leaves a numbered note, kept through the Sync that was running,
// and dropped only once a second later Sync has passed it.
func TestAnAnswerNoteIsDroppedByASecondLaterSync(t *testing.T) {
	t.Parallel()
	env, _ := waitingAsk(t)
	answered(t, env.AsParentWithPIN(t), askable, "yes")
	notes := func() int {
		n, err := store.QueryOne(t.Context(), env.DB, "count answer notes", store.Value[int], `SELECT count(*) FROM movie_answered`)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	for i, want := range []int{1, 1, 0} {
		if i > 0 {
			syncSeerr(t, env)
		}
		if n := notes(); n != want {
			t.Errorf("after %d Syncs, %d notes, want %d", i, n, want)
		}
	}
}
