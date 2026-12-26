package movies_test

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The stand-in's users are made up: 1 is the administrator the key acts as,
// 2 and 3 are plain users. The tests file grown-ups' asks as 2 and kids' as 3.
const (
	grownUpsUser = "2"
	kidsUser     = "3"
	// Films the stand-in has that nobody asked for. 1005 and 1201 are PG, so
	// a kid may see them; 1012 is PG-13, which is for grown-ups.
	askable = 1005
	hidden  = 1014
)

func askPath(id int) string { return filmPath(id, "/ask") }

// asking is an env with Seerr connected and both request users picked.
func asking(t *testing.T, seer *stand) *apitest.Env {
	t.Helper()
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	pick(t, env, seer.URL, grownUpsUser, kidsUser)
	return env
}

func pick(t *testing.T, env *apitest.Env, address, grownUps, kids string) {
	t.Helper()
	settings := map[string]string{"address": address}
	if grownUps != "" {
		settings["request_user_id"] = grownUps
	}
	if kids != "" {
		settings["kids_request_user_id"] = kids
	}
	resp := apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/seerr", wire.IntegrationInput{Settings: settings})
	apitest.WantStatus(t, resp, http.StatusOK)
}

// logTitlesOf is the titles in a person's log, as a reader sees them.
func logTitlesOf(t *testing.T, c *apitest.Client, personID int64) []string {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/log?personId="+strconv.FormatInt(personID, 10), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	entries := apitest.Decode[wire.PersonLog](t, resp).Entries
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Title)
	}
	return out
}

func askRows(t *testing.T, env *apitest.Env) int {
	t.Helper()
	n, err := store.QueryOne(t.Context(), env.DB, "count asks", store.Value[int], `SELECT count(*) FROM movie_asks`)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func filed(s *stand) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.filedAs)
}

func readFilm(t *testing.T, c *apitest.Client, id int) wire.FilmDetail {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, filmPath(id, ""), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.FilmDetail](t, resp)
}

func ask(t *testing.T, c *apitest.Client, id int) wire.FilmDetail {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodPost, askPath(id), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.FilmDetail](t, resp)
}

func waitingNotices(t *testing.T, c *apitest.Client) []wire.Notice {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var out []wire.Notice
	for _, n := range apitest.Decode[wire.NoticeList](t, resp).Notices {
		if n.Type == "movies.waiting" {
			out = append(out, n)
		}
	}
	return out
}

func TestAnAskIsFiledAsTheSeerrUserOfWhoAsked(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		as       func(*apitest.Env) *apitest.Client
		user     string
		by       func(*apitest.Env) *int64
		kidsUser string
	}{
		{
			"a parent", func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }, grownUpsUser,
			func(e *apitest.Env) *int64 { id := e.Person(t, "Alex").ID; return &id }, kidsUser,
		},
		{
			"a kid", func(e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, kidsUser,
			func(e *apitest.Env) *int64 { id := e.Person(t, "Fi").ID; return &id }, kidsUser,
		},
		{
			"a bare wall", func(e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, kidsUser,
			func(*apitest.Env) *int64 { return nil }, kidsUser,
		},
		{
			"a kid with no kids' user set", func(e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, grownUpsUser,
			func(e *apitest.Env) *int64 { id := e.Person(t, "Fi").ID; return &id }, "",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			env := seerrEnv(t, seer.URL, seerr.APIKey)
			pick(t, env, seer.URL, grownUpsUser, tc.kidsUser)
			syncSeerr(t, env)
			c := tc.as(env)
			got := ask(t, c, askable)
			want := tc.by(env)
			if got.State != "waiting" || got.SeerrStatus == nil || *got.SeerrStatus != "pendingApproval" ||
				(want == nil) != (got.AskedBy == nil) || (want != nil && *got.AskedBy != *want) || got.AskedByName != nil {
				t.Fatalf("answer: %+v", got.Film)
			}
			if f := filed(seer); !slices.Equal(f, []string{tc.user}) {
				t.Fatalf("filed as %v, want %s", f, tc.user)
			}
			if n := askRows(t, env); n != 1 {
				t.Fatalf("%d asks kept", n)
			}
			// A person's ask is in their log, with the film's name; the bare
			// wall's is in nobody's.
			if want != nil {
				if titles := logTitlesOf(t, env.AsParent(t), *want); !slices.Equal(titles, []string{"Asked for " + got.Title}) {
					t.Fatalf("the asker's log reads %q, want the ask named", titles)
				}
			}
			// The film says the same wherever it is read, and so does the
			// waiting shelf, before and after the next Sync reads Seerr's.
			for range 2 {
				for who, r := range map[string]*apitest.Client{"parent": env.AsParent(t), "wall": env.AsDevice(t)} {
					read := readFilm(t, r, askable)
					if read.State != "waiting" || (want == nil) != (read.AskedBy == nil) || read.AskedByName != nil {
						t.Errorf("%s reads %+v", who, read.Film)
					}
					if l := readSet(t, r, "waiting", "&limit=100"); !slices.Contains(shelfIDs(l), int64(askable)) {
						t.Errorf("%s: waiting shelf %v", who, shelfIDs(l))
					}
				}
				syncSeerr(t, env)
			}
		})
	}
}

func TestWhoAskedIsFromTheSessionNeverTheBody(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := asking(t, seer)
	fi, wren := env.Person(t, "Fi").ID, env.Person(t, "Wren").ID
	resp := apitest.Do(t, env.AsPerson(t, fi), http.MethodPost, askPath(askable), map[string]any{"askedBy": wren, "personId": wren, "userId": 1})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.FilmDetail](t, resp); got.AskedBy == nil || *got.AskedBy != fi {
		t.Fatalf("asked by %v, want %d", got.AskedBy, fi)
	}
	if f := filed(seer); !slices.Equal(f, []string{kidsUser}) {
		t.Fatalf("filed as %v", f)
	}
}

func TestWhoMayNotAsk(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		as     func(*apitest.Env) *apitest.Client
		film   int
		status int
	}{
		{"nobody enrolled", func(e *apitest.Env) *apitest.Client { return e.Anonymous() }, askable, http.StatusUnauthorized},
		{"a service token", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, askable, http.StatusForbidden},
		{"a kid for a grown-ups film", func(e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, hidden, http.StatusNotFound},
		{"a bare wall for a grown-ups film", func(e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, hidden, http.StatusNotFound},
		{"anyone for a film nobody knows", func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }, 4242, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			env := asking(t, seer)
			// What a kid cannot ask for, a parent can: it is the cut that refuses.
			resp := apitest.Do(t, tc.as(env), http.MethodPost, askPath(tc.film), nil)
			apitest.WantStatus(t, resp, tc.status)
			if f := filed(seer); len(f) != 0 || askRows(t, env) != 0 {
				t.Fatalf("filed %v, kept %d", f, askRows(t, env))
			}
		})
	}
	t.Run("a parent may ask for a grown-ups film", func(t *testing.T) {
		t.Parallel()
		seer := newStand(t)
		env := asking(t, seer)
		if got := ask(t, env.AsParent(t), hidden); got.State != "waiting" {
			t.Fatalf("%+v", got.Film)
		}
	})
}

func TestAskingThatCannotBeDone(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		prepare  func(*testing.T, *stand) *apitest.Env
		status   int
		sentence string
	}{
		{"no request user picked", func(t *testing.T, s *stand) *apitest.Env {
			env := seerrEnv(t, s.URL, seerr.APIKey)
			return env
		}, http.StatusConflict, "Asking is not set up. A parent sets it up in Admin."},
		{"only the kids' user picked, for a parent", func(t *testing.T, s *stand) *apitest.Env {
			env := seerrEnv(t, s.URL, seerr.APIKey)
			pick(t, env, s.URL, "", kidsUser)
			return env
		}, http.StatusConflict, "Asking is not set up. A parent sets it up in Admin."},
		{"Seerr not connected", func(t *testing.T, _ *stand) *apitest.Env {
			return seerrEnv(t, "", "")
		}, http.StatusConflict, "Seerr is not connected. A parent connects it in Admin."},
		{"Seerr down", func(t *testing.T, s *stand) *apitest.Env {
			env := asking(t, s)
			readFilm(t, env.AsParent(t), askable)
			s.set(func(s *stand) { s.down = true })
			return env
		}, http.StatusBadGateway, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			env := tc.prepare(t, seer)
			if tc.name == "Seerr not connected" {
				// A film nobody can read: none is kept.
				apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, askPath(askable), nil), http.StatusNotFound)
				return
			}
			if tc.name != "Seerr down" {
				readFilm(t, env.AsParent(t), askable)
			}
			sentence := apitest.WantProblem(t, apitest.Do(t, env.AsParent(t), http.MethodPost, askPath(askable), nil), tc.status)
			if tc.sentence != "" && sentence != tc.sentence {
				t.Errorf("sentence %q, want %q", sentence, tc.sentence)
			}
			if strings.Contains(sentence, seerr.APIKey) || strings.Contains(sentence, seer.URL) || sentence == "" {
				t.Errorf("sentence %q", sentence)
			}
			if askRows(t, env) != 0 {
				t.Fatalf("kept %d", askRows(t, env))
			}
			if state := readFilm(t, env.AsParent(t), askable).State; state != "available" {
				t.Fatalf("the film is %q", state)
			}
		})
	}
}

func TestSeerrRefusingTheAskKeepsNothing(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	pick(t, env, seer.URL, grownUpsUser, kidsUser)
	readFilm(t, env.AsParent(t), askable)
	// A request user Seerr no longer has is a 403 from Seerr.
	seer.set(func(s *stand) { s.fileStatus = http.StatusForbidden })
	sentence := apitest.WantProblem(t, apitest.Do(t, env.AsParent(t), http.MethodPost, askPath(askable), nil), http.StatusConflict)
	if sentence != "Seerr would not take the ask. A parent checks it in Admin." || askRows(t, env) != 0 {
		t.Fatalf("%q, kept %d", sentence, askRows(t, env))
	}
}

func TestAskingAgainChangesNothing(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		film  int
		state string
		first bool
	}{
		{"a film already waiting", 1008, "waiting", false},
		{"a film already coming", 1010, "coming", false},
		{"a film already at home", 1001, "home", false},
		{"a film this wall just asked for", askable, "waiting", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			env := asking(t, seer)
			syncSeerr(t, env)
			c := env.AsPerson(t, env.Person(t, "Fi").ID)
			want := 0
			if tc.first {
				ask(t, c, tc.film)
				want = 1
			}
			before := askRows(t, env)
			for range 3 {
				if got := ask(t, c, tc.film); got.State != tc.state {
					t.Fatalf("%+v", got.Film)
				}
			}
			if f := filed(seer); len(f) != want || askRows(t, env) != before {
				t.Fatalf("filed %v, kept %d (was %d)", f, askRows(t, env), before)
			}
		})
	}
}

func TestAsksAreLimited(t *testing.T) {
	t.Parallel()
	const person, house = "You can ask for 5 films an hour. Try again in a few minutes.", "The house can ask for 15 films an hour. Try again in a few minutes."
	// Asks that fail still spend: a kid cannot flood Seerr by asking while
	// it is down. Repeats of a film already asked for spend nothing (see
	// TestAskingAgainChangesNothing).
	prepare := func(t *testing.T) (*apitest.Env, *stand) {
		seer := newStand(t)
		env := asking(t, seer)
		readFilm(t, env.AsParent(t), askable)
		seer.set(func(s *stand) { s.down = true })
		return env, seer
	}
	t.Run("one person", func(t *testing.T) {
		t.Parallel()
		env, _ := prepare(t)
		fi := env.AsPerson(t, env.Person(t, "Fi").ID)
		for range 5 {
			apitest.WantStatus(t, apitest.Do(t, fi, http.MethodPost, askPath(askable), nil), http.StatusBadGateway)
		}
		if got := apitest.WantProblem(t, apitest.Do(t, fi, http.MethodPost, askPath(askable), nil), http.StatusTooManyRequests); got != person {
			t.Fatalf("%q", got)
		}
		// Another person is not held up by it.
		apitest.WantStatus(t, apitest.Do(t, env.AsPerson(t, env.Person(t, "Wren").ID), http.MethodPost, askPath(askable), nil), http.StatusBadGateway)
		// One ask comes back every 12 minutes.
		// (A fresh sign-in each time: a PIN session does not last that long.)
		env.Clock.Advance(11 * time.Minute)
		apitest.WantStatus(t, apitest.Do(t, env.AsPerson(t, env.Person(t, "Fi").ID), http.MethodPost, askPath(askable), nil), http.StatusTooManyRequests)
		env.Clock.Advance(2 * time.Minute)
		apitest.WantStatus(t, apitest.Do(t, env.AsPerson(t, env.Person(t, "Fi").ID), http.MethodPost, askPath(askable), nil), http.StatusBadGateway)
		apitest.WantStatus(t, apitest.Do(t, env.AsPerson(t, env.Person(t, "Fi").ID), http.MethodPost, askPath(askable), nil), http.StatusTooManyRequests)
	})
	t.Run("the house", func(t *testing.T) {
		t.Parallel()
		env, _ := prepare(t)
		for _, name := range []string{"Alex", "Jo", "Fi"} {
			c := env.AsPerson(t, env.Person(t, name).ID)
			for range 5 {
				apitest.WantStatus(t, apitest.Do(t, c, http.MethodPost, askPath(askable), nil), http.StatusBadGateway)
			}
		}
		wren := env.AsPerson(t, env.Person(t, "Wren").ID)
		if got := apitest.WantProblem(t, apitest.Do(t, wren, http.MethodPost, askPath(askable), nil), http.StatusTooManyRequests); got != house {
			t.Fatalf("%q", got)
		}
		env.Clock.Advance(time.Hour)
		wren = env.AsPerson(t, env.Person(t, "Wren").ID)
		apitest.WantStatus(t, apitest.Do(t, wren, http.MethodPost, askPath(askable), nil), http.StatusBadGateway)
	})
	t.Run("a bare wall is one asker", func(t *testing.T) {
		t.Parallel()
		env, _ := prepare(t)
		wall := env.AsDevice(t)
		for range 5 {
			apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, askPath(askable), nil), http.StatusBadGateway)
		}
		apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, askPath(askable), nil), http.StatusTooManyRequests)
	})
}

// answer approves or declines Seerr's request with the id, as its
// administrator does in Seerr.
func answerSeerr(t *testing.T, seer *stand, id int, verb string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, seer.URL+"/api/v1/request/"+strconv.Itoa(id)+"/"+verb, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Api-Key", seerr.APIKey)
	rec, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = rec.Body.Close()
	if rec.StatusCode != http.StatusOK {
		t.Fatalf("%s: %d", verb, rec.StatusCode)
	}
}

func TestTheSyncReadsBackTheApprovalAndTheNotice(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		verb, state, status string
	}{
		{"approve", "coming", "approved"},
		{"decline", "declined", "declined"},
	} {
		t.Run(tc.verb, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			env := asking(t, seer)
			parent := env.AsParent(t)
			fi := env.Person(t, "Fi").ID
			ask(t, env.AsPerson(t, fi), askable)
			// The parents hear of it, and the kids do not.
			notices := waitingNotices(t, parent)
			if len(notices) != 1 || notices[0].Subject != strconv.Itoa(askable) || !strings.Contains(notices[0].Title, "Fi") {
				t.Fatalf("notices: %+v", notices)
			}
			if n := waitingNotices(t, env.AsPerson(t, fi)); len(n) != 0 {
				t.Fatalf("a kid sees %+v", n)
			}
			// The Sync with nothing decided keeps it waiting and keeps the notice.
			syncSeerr(t, env)
			if got := readFilm(t, parent, askable); got.State != "waiting" || len(waitingNotices(t, parent)) != 1 {
				t.Fatalf("%+v", got.Film)
			}
			// Seerr's id for the request is kept, whether our ask or a later read
			// of Seerr's list made the row, so it can be approved or declined by it.
			requestOf := func(film int) int64 {
				id, err := store.QueryOne(t.Context(), env.DB, "get request id", store.Value[*int64],
					`SELECT seerr_request FROM movie_seerr_films WHERE tmdb_key = $1`, film)
				if err != nil || id == nil {
					t.Fatalf("film %d: %v %v", film, id, err)
				}
				return *id
			}
			if got := requestOf(askable); got != 7 {
				t.Fatalf("request id %d after the ask", got)
			}
			answerSeerr(t, seer, 7, tc.verb)
			syncSeerr(t, env)
			if got := requestOf(askable); got != 7 {
				t.Fatalf("request id %d after the sync", got)
			}
			if got := requestOf(1008); got != 1 {
				t.Fatalf("request id %d for a request made in Seerr", got)
			}
			got := readFilm(t, parent, askable)
			if got.State != tc.state || got.SeerrStatus == nil || *got.SeerrStatus != tc.status || got.AskedBy == nil || *got.AskedBy != fi {
				t.Fatalf("%+v", got.Film)
			}
			if n := waitingNotices(t, parent); len(n) != 0 {
				t.Fatalf("the notice stays: %+v", n)
			}
			if tc.verb != "decline" {
				return
			}
			// A declined film can be asked for again, by someone else.
			wren := env.Person(t, "Wren").ID
			again := ask(t, env.AsPerson(t, wren), askable)
			if again.State != "waiting" || again.AskedBy == nil || *again.AskedBy != wren {
				t.Fatalf("%+v", again.Film)
			}
		})
	}
}

func TestAParentPicksTheRequestUsersFromSeerrsList(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParentWithPIN(t)
	for _, field := range []string{"request_user_id", "kids_request_user_id"} {
		resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations/seerr/fields/"+field+"/choices", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		got := apitest.Decode[wire.IntegrationChoiceList](t, resp).Choices
		want := []wire.IntegrationChoice{{Value: "3", Label: "heron"}, {Value: "2", Label: "tern"}}
		if !slices.Equal(got, want) {
			t.Fatalf("%s: %+v, want %+v (the administrator is not offered)", field, got, want)
		}
		// Never an address.
		for _, c := range got {
			if strings.Contains(c.Label, "@") {
				t.Errorf("label %q", c.Label)
			}
		}
	}
	for _, tc := range []struct {
		name, value string
		status      int
	}{
		{"a plain user", "2", http.StatusOK},
		{"cleared", "", http.StatusOK},
		{"the administrator", "1", http.StatusUnprocessableEntity},
		{"one who manages requests", "4", http.StatusUnprocessableEntity},
		{"one who auto approves", "5", http.StatusUnprocessableEntity},
		{"one who auto approves movies", "6", http.StatusUnprocessableEntity},
		{"nobody in Seerr", "99", http.StatusUnprocessableEntity},
		{"not a number", "tern", http.StatusUnprocessableEntity},
		{"a number with a sign", "+2", http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/integrations/seerr",
				wire.IntegrationInput{Settings: map[string]string{"address": seer.URL, "kids_request_user_id": tc.value}})
			apitest.WantStatus(t, resp, tc.status)
		})
	}
}

func TestPickingNeedsAConnectedSeerr(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, "")
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations/seerr/fields/requestUserId/choices", nil)
	if resp.StatusCode == http.StatusOK && len(apitest.Decode[wire.IntegrationChoiceList](t, resp).Choices) != 0 {
		t.Fatal("choices without a key")
	}
}

func TestTheRequestUserFieldsAreChoicesWithTheirNames(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	fields := func() map[string]wire.IntegrationField {
		out := map[string]wire.IntegrationField{}
		for _, f := range seerrState(t, env).Fields {
			out[f.Key] = f
		}
		return out
	}
	// Both are drawn whether or not they are set, never required, and Seerr
	// stays connected with neither.
	for _, key := range []string{"request_user_id", "kids_request_user_id"} {
		f, ok := fields()[key]
		if !ok || f.Kind != "choice" || f.IsRequired || f.Value != "" || f.ValueName != "" {
			t.Fatalf("%s unset: %+v", key, f)
		}
	}
	if st := seerrState(t, env); st.Needs != nil {
		t.Fatalf("needs %+v", st.Needs)
	}
	// The hint: the sentence once it is connected (saving the address checks
	// it) and nobody files asks, nothing once a user is picked.
	const hintText = "Asking is not set up. Pick who files asks."
	if st := seerrState(t, env); st.State != "connected" || st.SetupHint != hintText {
		t.Fatalf("connected by the save, none picked: %q %q", st.State, st.SetupHint)
	}
	pick(t, env, seer.URL, "", kidsUser)
	if h := check(t, env, http.StatusOK).SetupHint; h != hintText {
		t.Fatalf("only the kids' user picked: %q", h)
	}
	pick(t, env, seer.URL, "", "")
	pick(t, env, seer.URL, grownUpsUser, "")
	if h := check(t, env, http.StatusOK).SetupHint; h != "" {
		t.Fatalf("hint with a user picked: %q", h)
	}
	got := fields()
	if f := got["request_user_id"]; f.Kind != "choice" || f.Value != grownUpsUser || f.ValueName != "tern" {
		t.Fatalf("picked: %+v", f)
	}
	if f := got["kids_request_user_id"]; f.Kind != "choice" || f.Value != "" || f.ValueName != "" {
		t.Fatalf("kids unset: %+v", f)
	}
	// Clearing is allowed.
	pick(t, env, seer.URL, "", "")
	if f := fields()["request_user_id"]; f.Value != "" || f.ValueName != "" {
		t.Fatalf("cleared: %+v", f)
	}
}

func TestAnAskSeerrApprovedOnItsOwnIsKeptTrueAndTheParentsToldOnce(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	// Picked while plain, then given the right to approve in Seerr.
	seer.set(func(s *stand) { s.usersPlain = true })
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	pick(t, env, seer.URL, "4", "5")
	seer.set(func(s *stand) { s.usersPlain = false })
	parent := env.AsParent(t)

	notices := func() []wire.Notice {
		resp := apitest.Do(t, parent, http.MethodGet, "/api/v1/notices", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		var out []wire.Notice
		for _, n := range apitest.Decode[wire.NoticeList](t, resp).Notices {
			if n.Type == "movies.selfApproved" {
				out = append(out, n)
			}
		}
		return out
	}
	first := ask(t, parent, askable)
	if first.State != "coming" || first.SeerrStatus == nil || *first.SeerrStatus != "approved" {
		t.Fatalf("the true state is hidden: %+v", first.Film)
	}
	got := notices()
	if len(got) != 1 || got[0].Title != "Seerr approved an ask on its own. Check who files asks in Admin." {
		t.Fatalf("notices: %+v", got)
	}
	if n := apitest.Decode[wire.NoticeList](t, apitest.Do(t, env.AsPerson(t, env.Person(t, "Fi").ID), http.MethodGet, "/api/v1/notices", nil)).Notices; slices.ContainsFunc(n, func(n wire.Notice) bool { return n.Type == "movies.selfApproved" }) {
		t.Fatalf("a kid sees %+v", n)
	}
	// The subject is the film: another film's ask is its own notice, so a
	// parent who dismissed the first one is still told of the next.
	ask(t, parent, 1201)
	if got := notices(); len(got) != 2 || got[0].Subject == got[1].Subject {
		t.Fatalf("another film: %+v", got)
	}
	if n := len(waitingNotices(t, parent)); n != 0 {
		t.Fatalf("a waiting notice for an approved ask: %d", n)
	}
}
