package movies_test

import (
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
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
	seer := newStand(t)
	env := asking(t, seer)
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

// Two parents on two copies of the server answer one film at the same moment:
// one call reaches Seerr, and both are told the film is answered.
func TestTwoCopiesAnswerOneFilmWithOneCall(t *testing.T) {
	t.Parallel()
	env, seer := waitingAsk(t)
	twin := env.Twin(t)
	clients := []*apitest.Client{env.AsParentWithPIN(t), twin.AsParentWithPIN(t)}
	got := make([]wire.FilmDetail, len(clients))
	var wg sync.WaitGroup
	for i, c := range clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := answer(t, c, askable, "yes")
			apitest.WantStatus(t, resp, http.StatusOK)
			got[i] = apitest.Decode[wire.FilmDetail](t, resp)
		}()
	}
	wg.Wait()
	if n := seer.count("answer"); n != 1 {
		t.Errorf("%d answers made to Seerr", n)
	}
	for i, g := range got {
		if g.State != "coming" {
			t.Errorf("copy %d says %q", i, g.State)
		}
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
