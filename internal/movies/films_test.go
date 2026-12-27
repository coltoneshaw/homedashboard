package movies_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Films of the stand-in Seerr (internal/mock/seerr): 1001 is G and at home,
// 1004 is PG and at home, 1014 is R. 1008 is pending, 1010 processing, 1006
// declined (status 1), 1005 has no mediaInfo, 1009 has an unknown status
// number, 1105 has no poster and 1104 is flagged adult.
const (
	toyStory = 1001
	shrek    = 1004
	alien    = 1014
	noPoster = 1105
)

// stand is the stand-in Seerr behind a counter, with the ways to make it
// misbehave.
type stand struct {
	*httptest.Server
	mu    sync.Mutex
	calls map[string]int
	down  bool
	// detailsDown makes only film details fail.
	detailsDown bool
	posterBody  []byte
	// posterMode makes the image proxy misbehave: "redirect" sends the
	// reader to another host, "drop" closes the connection unanswered.
	posterMode string
	movieEdit  func(map[string]any)
	// listEdit changes what a discover list answers; path is the list's.
	listEdit func(path string, page int, m map[string]any)
	// mirrorEdit changes what the request and media lists answer.
	mirrorEdit func(path string, m map[string]any)
	// missing are film ids Seerr answers 404 for; hits counts the reads of each.
	missing map[int]bool
	// broken are film ids Seerr answers 500 for, as it does when the film
	// database behind it has no such film.
	broken    map[int]bool
	hits      map[int]int
	imageKeys atomic.Int32 // image calls that carried a key
	// filedAs is the X-API-User of each request filed, in order.
	filedAs []string
	// fileStatus, when set, is what filing a request answers.
	fileStatus int
	// usersPlain makes the list of users say every user holds only the right
	// to request, as if their rights were given later.
	usersPlain bool
	// answerStatus, when set, is what approving or declining a request
	// answers; requestGone makes reading one request a 404; answerDelay holds
	// each answer for a moment, so that two can meet.
	answerStatus int
	requestGone  bool
	answerDelay  time.Duration
	// answerGate, when set, holds every answer until it is closed, so a test
	// controls when the call to Seerr returns and no clock decides it.
	answerGate chan struct{}
	// answerThenDrop makes an answer reach Seerr, which acts on it, and then
	// cuts the connection before saying so.
	answerThenDrop bool
}

func (s *stand) usersPlainNow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.usersPlain
}

func newStand(t *testing.T) *stand {
	t.Helper()
	inner := seerr.New(func() time.Time { return apitest.Now })
	s := &stand{calls: map[string]int{}}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		kind := ""
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/v1/movie/"):
			kind = "movie"
		case strings.HasPrefix(r.URL.Path, "/api/v1/request/") && r.Method == http.MethodPost:
			kind = "answer"
		case strings.HasPrefix(r.URL.Path, "/api/v1/request/") && r.Method == http.MethodGet:
			kind = "one"
		case strings.HasPrefix(r.URL.Path, "/api/v1/discover/"):
			kind = "list"
		case r.URL.Path == "/api/v1/request" && r.Method == http.MethodGet:
			kind = "request"
		case r.URL.Path == "/api/v1/request" && r.Method == http.MethodPost:
			kind = "file"
		case r.URL.Path == "/api/v1/media":
			kind = "media"
		case r.URL.Path == "/api/v1/search":
			kind = "search"
		case strings.HasPrefix(r.URL.Path, "/imageproxy/"):
			kind = "poster"
			if r.Header.Get("X-Api-Key") != "" {
				s.imageKeys.Add(1)
			}
		}
		s.mu.Lock()
		if kind != "" {
			s.calls[kind]++
		}
		if kind == "file" {
			s.filedAs = append(s.filedAs, r.Header.Get("X-API-User"))
		}
		gone, broke := false, false
		if kind == "movie" {
			id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/api/v1/movie/"))
			if s.hits == nil {
				s.hits = map[int]int{}
			}
			s.hits[id]++
			gone = s.missing[id]
			broke = s.broken[id]
		}
		posterMode, down, detailsDown, body, edit, listEdit, mirrorEdit, fileStatus := s.posterMode, s.down, s.detailsDown, s.posterBody, s.movieEdit, s.listEdit, s.mirrorEdit, s.fileStatus
		answerStatus, requestGone, answerDelay, dropAfter := s.answerStatus, s.requestGone, s.answerDelay, s.answerThenDrop
		gate := s.answerGate
		s.mu.Unlock()
		if kind == "answer" && answerDelay > 0 {
			time.Sleep(answerDelay)
		}
		if kind == "answer" && gate != nil {
			<-gate
		}
		plainUsers := r.URL.Path == "/api/v1/user" && s.usersPlainNow()
		switch {
		case plainUsers:
			rec := httptest.NewRecorder()
			inner.ServeHTTP(rec, r)
			var m map[string]any
			if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &m) != nil {
				inner.ServeHTTP(w, r)
				return
			}
			rows, _ := m["results"].([]any)
			for _, row := range rows {
				if u, ok := row.(map[string]any); ok {
					u["permissions"] = 32
				}
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(m)
		case kind == "poster" && posterMode == "redirect":
			http.Redirect(w, r, "http://elsewhere.invalid/secret/p.jpg", http.StatusFound)
		case kind == "poster" && posterMode == "drop":
			if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
				_ = conn.Close()
			}
		case gone:
			w.WriteHeader(http.StatusNotFound)
		case broke:
			w.WriteHeader(http.StatusInternalServerError)
		case kind == "answer" && dropAfter:
			inner.ServeHTTP(httptest.NewRecorder(), r)
			if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
				_ = conn.Close()
			}
		case kind == "answer" && answerStatus != 0:
			w.WriteHeader(answerStatus)
		case kind == "one" && requestGone:
			w.WriteHeader(http.StatusNotFound)
		case kind == "file" && fileStatus != 0:
			w.WriteHeader(fileStatus)
		case kind == "movie" && detailsDown:
			w.WriteHeader(http.StatusInternalServerError)
		case kind != "" && down:
			// A proxy that quotes the key it was sent.
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = io.WriteString(w, `{"message":"down `+r.Header.Get("X-Api-Key")+`"}`)
		case kind == "poster" && body != nil:
			w.Header().Set("Content-Type", "image/jpg")
			_, _ = w.Write(body)
		case kind == "list" && listEdit != nil:
			rec := httptest.NewRecorder()
			inner.ServeHTTP(rec, r)
			var m map[string]any
			if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &m) != nil {
				inner.ServeHTTP(w, r)
				return
			}
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			listEdit(r.URL.Path, page, m)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(m)
		case (kind == "request" || kind == "media") && mirrorEdit != nil:
			rec := httptest.NewRecorder()
			inner.ServeHTTP(rec, r)
			var m map[string]any
			if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &m) != nil {
				inner.ServeHTTP(w, r)
				return
			}
			mirrorEdit(r.URL.Path, m)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(m)
		case kind == "movie" && strings.HasPrefix(strings.TrimPrefix(r.URL.Path, "/api/v1/movie/"), "7"):
			// Made-up films the test added to a list: one plain G film each.
			id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/api/v1/movie/"))
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": id, "title": "Made up " + strconv.Itoa(id), "releaseDate": "2026-12-01", "runtime": 90, "adult": false,
				"releases": map[string]any{"results": []any{map[string]any{"iso_3166_1": "US", "release_dates": []any{
					map[string]any{"certification": "G", "type": 3, "release_date": "2026-12-01T00:00:00.000Z"},
				}}}},
			})
		case kind == "movie" && edit != nil:
			rec := httptest.NewRecorder()
			inner.ServeHTTP(rec, r)
			var m map[string]any
			if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &m) != nil {
				inner.ServeHTTP(w, r)
				return
			}
			edit(m)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(m)
		default:
			inner.ServeHTTP(w, r)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *stand) count(kind string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls[kind]
}

func (s *stand) set(f func(*stand)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(s)
}

func filmPath(id int, tail string) string {
	return fmt.Sprintf("/api/v1/movies/films/%d%s", id, tail)
}

func readBody(t *testing.T, resp *http.Response) []byte {
	t.Helper()
	b, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func filmRows(t *testing.T, env *apitest.Env) int {
	t.Helper()
	n, err := store.QueryOne(t.Context(), env.DB, "count films", store.Value[int], `SELECT count(*) FROM movie_films`)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAFilmIsReadOnceThenServedFromItsRow(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)

	for range 3 {
		resp := apitest.Do(t, parent, http.MethodGet, filmPath(toyStory, ""), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		got := apitest.Decode[wire.FilmDetail](t, resp)
		if got.ID != toyStory || got.Title != "Toy Story" || got.Age != "everyone" || got.State != "home" || got.IsFriday ||
			got.RuntimeMin == nil || *got.RuntimeMin != 81 || got.Certification == nil || *got.Certification != "G" ||
			got.ReleaseDate == nil || *got.ReleaseDate != "1995-11-22" || got.Overview == nil ||
			got.PosterVersion == nil || len(*got.PosterVersion) != 8 || got.AskedBy != nil {
			t.Fatalf("film = %+v", got)
		}
	}
	if n := seer.count("movie"); n != 1 {
		t.Fatalf("Seerr was asked %d times for the film, want 1", n)
	}

	env.Clock.Advance(7*24*time.Hour - time.Minute)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, filmPath(toyStory, ""), nil), http.StatusOK)
	if n := seer.count("movie"); n != 1 {
		t.Fatalf("a film just under 7 days old was read again: %d calls", n)
	}
	env.Clock.Advance(2 * time.Minute)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, filmPath(toyStory, ""), nil), http.StatusOK)
	if n := seer.count("movie"); n != 2 {
		t.Fatalf("a film past 7 days old was asked again %d times in all, want 2", n)
	}
}

func TestAFilmsStateFollowsSeerrsMediaStatus(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	for _, tc := range []struct {
		name  string
		id    int
		state string
	}{
		{"status 5 is home", toyStory, "home"},
		{"status 2, pending, is coming", 1008, "coming"},
		{"status 3, processing, is coming", 1010, "coming"},
		{"status 1, unknown, is available", 1006, "available"},
		{"no mediaInfo is available", 1005, "available"},
		{"a status number nobody knows is available", 1009, "available"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, env.AsParent(t), http.MethodGet, filmPath(tc.id, ""), nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			if got := apitest.Decode[wire.FilmDetail](t, resp); got.State != tc.state {
				t.Fatalf("state %q, want %q", got.State, tc.state)
			}
		})
	}
}

func TestWhoSeesAFilmAndItsPoster(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	fi := env.Person(t, "Fi").ID
	parent := env.AsParent(t)
	readers := map[string]*apitest.Client{"parent": parent, "kid": env.AsPerson(t, fi), "wall": env.AsDevice(t)}
	// A parent reads each once so every film is kept.
	for _, id := range []int{toyStory, shrek, alien} {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, filmPath(id, ""), nil), http.StatusOK)
	}

	type row struct {
		reader string
		id     int
		want   int
	}
	check := func(t *testing.T, rows []row) {
		t.Helper()
		for _, tc := range rows {
			for _, tail := range []string{"", "/poster"} {
				resp := apitest.Do(t, readers[tc.reader], http.MethodGet, filmPath(tc.id, tail), nil)
				if resp.StatusCode != tc.want {
					t.Errorf("%s reads film %d%s: %d, want %d", tc.reader, tc.id, tail, resp.StatusCode, tc.want)
				}
				_ = resp.Body.Close()
			}
		}
	}
	check(t, []row{
		{"parent", toyStory, 200},
		{"parent", shrek, 200},
		{"parent", alien, 200},
		{"kid", toyStory, 200},
		{"kid", shrek, 200},
		{"kid", alien, 404},
		{"wall", toyStory, 200},
		{"wall", shrek, 200},
		{"wall", alien, 404},
	})

	// A film nobody may see answers as an id nobody knows does.
	hidden := apitest.Do(t, readers["kid"], http.MethodGet, filmPath(alien, ""), nil)
	unknown := apitest.Do(t, readers["kid"], http.MethodGet, filmPath(424242, ""), nil)
	hb, ub := readBody(t, hidden), readBody(t, unknown)
	if hidden.StatusCode != http.StatusNotFound || unknown.StatusCode != http.StatusNotFound || !bytes.Equal(hb, ub) {
		t.Fatalf("hidden %d %s, unknown %d %s", hidden.StatusCode, hb, unknown.StatusCode, ub)
	}

	// Opening Grown-ups to Fi lets Fi see it and no one else.
	setRule(t, env, "movies.films.grownups", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{fi}})
	check(t, []row{{"kid", alien, 200}, {"wall", alien, 404}, {"parent", alien, 200}})

	// Closing 7 and up takes Shrek from the wall.
	setRule(t, env, "movies.films.sevenup", wire.VisibilityInput{Audience: "parents"})
	check(t, []row{{"wall", shrek, 404}, {"wall", toyStory, 200}})
}

func TestAnUnknownFilmIsNotFoundAndNotKept(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	wall := env.AsDevice(t)
	for range 2 {
		apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, filmPath(424242, ""), nil), http.StatusNotFound)
	}
	if n := filmRows(t, env); n != 0 {
		t.Fatalf("%d films kept for an id Seerr does not know", n)
	}
	if n := seer.count("movie"); n != 1 {
		t.Fatalf("Seerr was asked %d times, want 1 inside the retry time", n)
	}
	env.Clock.Advance(11 * time.Minute)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, filmPath(424242, ""), nil), http.StatusNotFound)
	if n := seer.count("movie"); n != 2 {
		t.Fatalf("Seerr was asked %d times after the retry time, want 2", n)
	}
	for _, id := range []string{"0", "-1", "2147483648", "abc"} {
		resp := apitest.Do(t, wall, http.MethodGet, "/api/v1/movies/films/"+id, nil)
		if resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("id %s: %d, want 422", id, resp.StatusCode)
		}
		_ = resp.Body.Close()
	}
}

func TestUnknownIdsAreBudgetedAcrossReaders(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	wall := env.AsDevice(t)
	parent := env.AsParent(t)
	const budget = 30
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, filmPath(toyStory, ""), nil), http.StatusOK)
	for i := range 200 {
		apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, filmPath(500000+i, ""), nil), http.StatusNotFound)
	}
	if n := seer.count("movie") - 1; n > budget {
		t.Fatalf("200 unknown ids made %d Seerr calls, budget %d", n, budget)
	}
	// A known film answers while the budget is spent.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, filmPath(toyStory, ""), nil), http.StatusOK)
	before := seer.count("movie")
	// Not remembered as missing: a minute on, the same id is asked again.
	env.Clock.Advance(time.Minute)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, filmPath(500199, ""), nil), http.StatusNotFound)
	if n := seer.count("movie"); n != before+1 {
		t.Fatalf("after the refill Seerr calls went %d to %d, want one more", before, n)
	}
}

func TestWhenSeerrIsDown(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	var logged apitest.LogBuffer
	log := slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
	env := seerrEnv(t, seer.URL, seerr.APIKey, apitest.WithLog(log))
	parent := env.AsParent(t)
	seer.set(func(s *stand) { s.down = true })

	// Nothing kept: not found.
	resp := apitest.Do(t, parent, http.MethodGet, filmPath(toyStory, ""), nil)
	body := readBody(t, resp)
	if resp.StatusCode != http.StatusNotFound || bytes.Contains(body, []byte(seerr.APIKey)) {
		t.Fatalf("down with nothing kept: %d %s", resp.StatusCode, body)
	}

	// A row that is kept is answered, old as it is.
	seer.set(func(s *stand) { s.down = false })
	env.Clock.Advance(11 * time.Minute)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, filmPath(toyStory, ""), nil), http.StatusOK)
	seer.set(func(s *stand) { s.down = true })
	env.Clock.Advance(8 * 24 * time.Hour)
	before := seer.count("movie")
	for range 3 {
		resp := apitest.Do(t, parent, http.MethodGet, filmPath(toyStory, ""), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		if got := apitest.Decode[wire.FilmDetail](t, resp); got.Title != "Toy Story" {
			t.Fatalf("film = %+v", got)
		}
	}
	if n := seer.count("movie") - before; n != 1 {
		t.Fatalf("a broken Seerr was asked %d times in a row, want 1", n)
	}
	if bytes.Contains(logged.Bytes(), []byte(seerr.APIKey)) {
		t.Fatal("the key is in the log")
	}
}

func TestAPosterIsFetchedOnceKeptAndAnsweredWithItsHeaders(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	wall := env.AsDevice(t)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, filmPath(toyStory, ""), nil), http.StatusOK)

	get := func(c *apitest.Client, query string) (*http.Response, []byte) {
		resp := apitest.Do(t, c, http.MethodGet, filmPath(toyStory, "/poster"+query), nil)
		return resp, readBody(t, resp)
	}
	resp, body := get(wall, "?v=abc")
	apitest.WantStatus(t, resp, http.StatusOK)
	etag := resp.Header.Get("ETag")
	if resp.Header.Get("Content-Type") != "image/jpeg" || resp.Header.Get("Cache-Control") != "private, max-age=86400" ||
		resp.Header.Get("X-Content-Type-Options") != "nosniff" || etag == "" || !bytes.HasPrefix(body, []byte{0xFF, 0xD8, 0xFF}) {
		t.Fatalf("headers %v, %d bytes", resp.Header, len(body))
	}
	if seer.imageKeys.Load() != 0 {
		t.Fatal("the key was sent to the image proxy")
	}

	// Again, with another query: the same bytes, kept.
	resp2, body2 := get(wall, "?v=other&size=huge")
	if resp2.StatusCode != http.StatusOK || resp2.Header.Get("ETag") != etag || !bytes.Equal(body, body2) {
		t.Fatalf("second answer %d %v", resp2.StatusCode, resp2.Header)
	}
	if n := seer.count("poster"); n != 1 {
		t.Fatalf("the proxy was called %d times, want 1", n)
	}

	// A screen that has it is told so.
	resp3 := apitest.Do(t, wall.With("If-None-Match", etag), http.MethodGet, filmPath(toyStory, "/poster"), nil)
	if b := readBody(t, resp3); resp3.StatusCode != http.StatusNotModified || len(b) != 0 {
		t.Fatalf("conditional answer %d with %d bytes", resp3.StatusCode, len(b))
	}
	resp4 := apitest.Do(t, wall.With("If-None-Match", `"other"`), http.MethodGet, filmPath(toyStory, "/poster"), nil)
	apitest.WantStatus(t, resp4, http.StatusOK)
	_ = resp4.Body.Close()

	// After 30 days it is fetched again, and its ETag moves with the time.
	env.Clock.Advance(30*24*time.Hour + time.Minute)
	resp5, _ := get(wall, "")
	if resp5.StatusCode != http.StatusOK || resp5.Header.Get("ETag") == etag || seer.count("poster") != 2 {
		t.Fatalf("after 30 days: %d, etag %q, %d proxy calls", resp5.StatusCode, resp5.Header.Get("ETag"), seer.count("poster"))
	}
}

func TestAPosterThatCannotBeKeptIsNotFound(t *testing.T) {
	t.Parallel()
	jpeg := func(n int) []byte { return append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, n)...) }
	for _, tc := range []struct {
		name string
		set  func(*stand)
		id   int
	}{
		{"not a JPEG", func(s *stand) { s.posterBody = []byte("<html>not a picture</html>") }, toyStory},
		{"a PNG", func(s *stand) { s.posterBody = []byte("\x89PNG\r\n\x1a\n") }, toyStory},
		{"empty", func(s *stand) { s.posterBody = []byte{} }, toyStory},
		{"over 2 MiB", func(s *stand) { s.posterBody = jpeg(2<<20 - 3) }, toyStory},
		{"Seerr down", func(s *stand) { s.down = true }, toyStory},
		{"the path does not match", func(s *stand) {
			s.movieEdit = func(m map[string]any) { m["posterPath"] = "/../../etc/passwd.jpg" }
		}, toyStory},
		{"the film has no poster", func(*stand) {}, noPoster},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			seer := newStand(t)
			env := seerrEnv(t, seer.URL, seerr.APIKey)
			parent := env.AsParent(t)
			// The film is read while Seerr is well, except for an edited answer.
			seer.set(func(s *stand) { s.movieEdit = nil })
			if tc.name == "the path does not match" {
				tc.set(seer)
			}
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, filmPath(tc.id, ""), nil), http.StatusOK)
			if tc.name != "the path does not match" {
				seer.set(tc.set)
			}
			for range 2 {
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, filmPath(tc.id, "/poster"), nil), http.StatusNotFound)
			}
			wantCalls := 1 // the second ask is inside the retry time
			if tc.name == "the path does not match" || tc.name == "the film has no poster" {
				wantCalls = 0
			}
			if n := seer.count("poster"); n != wantCalls {
				t.Fatalf("the proxy was called %d times, want %d", n, wantCalls)
			}
			n, err := store.QueryOne(t.Context(), env.DB, "count posters", store.Value[int], `SELECT count(*) FROM movie_posters`)
			if err != nil || n != 0 {
				t.Fatalf("%d posters kept, %v", n, err)
			}
			if wantCalls == 1 {
				// Not asked again for 10 minutes, then asked again.
				env.Clock.Advance(11 * time.Minute)
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, filmPath(tc.id, "/poster"), nil), http.StatusNotFound)
				if n := seer.count("poster"); n != 2 {
					t.Fatalf("after the retry time the proxy was called %d times, want 2", n)
				}
			}
		})
	}
}

func TestAPosterOfAnUnknownFilmIsNotFetched(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodGet, filmPath(toyStory, "/poster"), nil), http.StatusNotFound)
	if seer.count("poster") != 0 {
		t.Fatal("a poster was fetched for a film nobody had read")
	}
}

func TestAnOldPosterIsServedWhenSeerrIsDown(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	wall := env.AsDevice(t)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, filmPath(toyStory, ""), nil), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, filmPath(toyStory, "/poster"), nil), http.StatusOK)
	env.Clock.Advance(31 * 24 * time.Hour)
	seer.set(func(s *stand) { s.down = true })
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, filmPath(toyStory, "/poster"), nil), http.StatusOK)
}

func TestTwoFirstReadsOfOneFilmMakeOneRow(t *testing.T) {
	t.Parallel()
	seer := newStand(t)
	env := seerrEnv(t, seer.URL, seerr.APIKey)
	parent := env.AsParent(t)
	var wg sync.WaitGroup
	var bad atomic.Int32
	for range 6 {
		wg.Go(func() {
			resp, err := http.DefaultClient.Do(mustRequest(t, parent, filmPath(toyStory, ""), env.URL))
			if err != nil || resp.StatusCode != http.StatusOK {
				bad.Add(1)
			}
			if resp != nil {
				_ = resp.Body.Close()
			}
		})
	}
	wg.Wait()
	if bad.Load() != 0 {
		t.Fatalf("%d of the reads failed", bad.Load())
	}
	if n := filmRows(t, env); n != 1 {
		t.Fatalf("%d rows", n)
	}
	if n := seer.count("movie"); n != 1 {
		t.Fatalf("Seerr was asked %d times, want 1", n)
	}
}

func mustRequest(t *testing.T, c *apitest.Client, path, root string) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, root+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	c.Sign(req)
	return req
}
