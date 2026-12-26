// Package seerr is a stand-in for a Seerr server (https://github.com/seerr-team/seerr)
// that anyone can run: the calls internal/movies makes, over made-up data and
// posters drawn by the server itself. It holds no real key, no real poster and
// nothing that reaches the internet. Run it with `make mock` and point the
// server at it with MOCK_SEERR_URL.
//
// Shapes follow Seerr's own OpenAPI file (seerr-api.yml, develop branch) for
// /status, /auth/me, /search, /discover/movies, /discover/movies/upcoming,
// /movie/{id}, /request, /media and /user, including the page envelope
// (pageInfo and results for /request, /media and /user; page, totalPages,
// totalResults and results for search and discover). Three things come from
// Seerr's source and not from that file, and are unverified here: pageInfo
// also carries pageSize, a media row also says mediaType, and the image proxy
// (/imageproxy/tmdb/t/p/w500/<file>.jpg, which needs no key) is not in the file
// at all. A user has no email and no avatar here, which the file lists but a
// reader never needs.
//
// It follows what a real Seerr 3.5.1 was seen to do (the comment titled
// "Verified on a real Seerr" on issue 476). The key is in the X-Api-Key
// header: with none the answer is a 401, with a wrong one a 403, on every
// route but /status and the image proxy, so a real key sent here by mistake is
// refused and never kept. The key is never written to a log or an answer.
// X-API-User makes a call as that user: an id nobody has is a 403. A request
// filed as a plain user waits for approval (status 1); filed as the
// administrator, or with userId in the body, it is approved at once (status 2).
//
// The films are fourteen real, well-known ones whose title, year, running time
// and US certification are facts, and invented ones for the cases a reader has
// to survive: not rated, an empty certification, no US entry, adult, and no
// poster. The ids are made up and are not TMDB's. Media statuses are spread
// (available, processing, pending, unknown, and one number no code knows) and
// requests cover statuses 1 to 5. POST /request is kept in memory, so a later
// GET shows it, until the stand-in restarts.
package seerr

import (
	"cmp"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/movies"
)

// APIKey is the only key the stand-in accepts. The app uses it in place of
// the environment's whenever it is rerouted here, so a real key is never
// sent to a stand-in.
const APIKey = movies.StandInAPIKey

const (
	searchPage = 20
	maxTake    = 100
)

type user struct {
	ID          int    `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	UserType    int    `json:"userType"`
	Permissions int    `json:"permissions"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
	Requests    int    `json:"requestCount"`
}

type mediaInfo struct {
	ID        int    `json:"id"`
	TmdbID    int    `json:"tmdbId"`
	MediaType string `json:"mediaType"`
	Status    int    `json:"status"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type mediaRequest struct {
	ID          int       `json:"id"`
	Status      int       `json:"status"`
	Media       mediaInfo `json:"media"`
	CreatedAt   string    `json:"createdAt"`
	UpdatedAt   string    `json:"updatedAt"`
	RequestedBy user      `json:"requestedBy"`
	ModifiedBy  *user     `json:"modifiedBy"`
	Type        string    `json:"type"`
	Is4k        bool      `json:"is4k"`
	CanRemove   bool      `json:"canRemove"`
	Seasons     []any     `json:"seasons"`
}

type pageInfo struct {
	Page     int `json:"page"`
	Pages    int `json:"pages"`
	PageSize int `json:"pageSize"`
	Results  int `json:"results"`
}

// kept is one request as stored.
type kept struct {
	id, status, tmdb, by int
	media                string
	at                   time.Time
}

// Seerr's permission bits that make a plain movie request approve itself, as
// in its server/lib/permissions.ts. The 4K and TV ones do not apply to a
// plain movie request.
const (
	permAdmin            = 2
	permManageRequests   = 16
	permAutoApprove      = 128
	permAutoApproveMovie = 256
)

// approvesOwn is whether a request filed as a user with these permissions is
// approved at once.
func approvesOwn(permissions int) bool {
	return permissions&(permAdmin|permManageRequests|permAutoApprove|permAutoApproveMovie) != 0
}

type server struct {
	mux   *http.ServeMux
	today time.Time
	now   func() time.Time
	users []user

	mu       sync.Mutex
	requests []kept
	status   map[int]int // media status by tmdb id
	nextID   int
	drawn    map[int][]byte
}

// New builds the stand-in. Invented films are dated from now, so there is
// always something upcoming and something just out.
func New(now func() time.Time) http.Handler {
	if now == nil {
		now = time.Now
	}
	at := now().UTC()
	s := &server{
		mux: http.NewServeMux(), now: now, today: at.Truncate(24 * time.Hour),
		status: map[int]int{9001: 3}, drawn: map[int][]byte{}, nextID: 7,
	}
	stamp := s.today.AddDate(-1, 0, 0).Format(time.RFC3339)
	s.users = []user{
		{ID: 1, Username: "marlow", DisplayName: "marlow", UserType: 1, Permissions: 2, CreatedAt: stamp, UpdatedAt: stamp},
		{ID: 2, Username: "tern", DisplayName: "tern", UserType: 1, Permissions: 32, CreatedAt: stamp, UpdatedAt: stamp},
		{ID: 3, Username: "heron", DisplayName: "heron", UserType: 1, Permissions: 32, CreatedAt: stamp, UpdatedAt: stamp},
		// Plain users who hold one right that approves their own requests.
		{ID: 4, Username: "ibis", DisplayName: "ibis", UserType: 1, Permissions: 32 | permManageRequests, CreatedAt: stamp, UpdatedAt: stamp},
		{ID: 5, Username: "kite", DisplayName: "kite", UserType: 1, Permissions: 32 | permAutoApprove, CreatedAt: stamp, UpdatedAt: stamp},
		{ID: 6, Username: "lark", DisplayName: "lark", UserType: 1, Permissions: 32 | permAutoApproveMovie, CreatedAt: stamp, UpdatedAt: stamp},
	}
	for _, f := range films {
		if f.media != 0 {
			s.status[f.id] = f.media
		}
	}
	for i, r := range []struct{ status, tmdb, by int }{
		{1, 1008, 2}, {2, 1010, 3}, {3, 1006, 2}, {4, 1009, 3}, {5, 1011, 1},
	} {
		s.requests = append(s.requests, kept{id: i + 1, status: r.status, tmdb: r.tmdb, by: r.by, media: "movie", at: s.today.AddDate(0, 0, -(i + 1))})
	}
	s.requests = append(s.requests, kept{id: 6, status: 2, tmdb: 9001, by: 2, media: "tv", at: s.today.AddDate(0, 0, -6)})

	s.mux.HandleFunc("GET /api/v1/status", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]any{"version": "3.5.2", "commitTag": "", "updateAvailable": false, "commitsBehind": 0, "restartRequired": false})
	})
	s.mux.HandleFunc("GET /api/v1/auth/me", s.keyed(s.me))
	s.mux.HandleFunc("GET /api/v1/search", s.keyed(s.search))
	s.mux.HandleFunc("GET /api/v1/discover/movies", s.keyed(s.discover))
	s.mux.HandleFunc("GET /api/v1/discover/movies/upcoming", s.keyed(s.upcoming))
	s.mux.HandleFunc("GET /api/v1/movie/{id}", s.keyed(s.movie))
	s.mux.HandleFunc("GET /api/v1/request", s.keyed(s.listRequests))
	s.mux.HandleFunc("POST /api/v1/request", s.keyed(s.postRequest))
	s.mux.HandleFunc("GET /api/v1/request/{id}", s.keyed(s.oneRequest))
	s.mux.HandleFunc("POST /api/v1/request/{id}/{answer}", s.keyed(s.answer))
	s.mux.HandleFunc("GET /api/v1/media", s.keyed(s.listMedia))
	s.mux.HandleFunc("GET /api/v1/user", s.keyed(s.listUsers))
	s.mux.HandleFunc("GET /imageproxy/{provider}/t/p/{size}/{file}", s.image)
	return s.mux
}

// keyed is a route that needs the key. With none Seerr answers 401 and with a
// wrong one 403; a reader treats both as a connection to make again. The
// handler gets who the call is made as: the key's own user, or the one
// X-API-User names.
func (s *server) keyed(next func(http.ResponseWriter, *http.Request, user)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch key := r.Header.Get("X-Api-Key"); {
		case key == "":
			reply(w, http.StatusUnauthorized, map[string]any{"message": "cookie 'connect.sid' required", "name": "AuthenticationError"})
			return
		case key != APIKey:
			reply(w, http.StatusForbidden, map[string]any{"status": 403, "error": "You do not have permission to access this endpoint"})
			return
		}
		as := s.users[0]
		if raw := r.Header.Get("X-API-User"); raw != "" {
			id, err := strconv.Atoi(raw)
			found := false
			for _, u := range s.users {
				if err == nil && u.ID == id {
					as, found = u, true
				}
			}
			if !found {
				w.WriteHeader(http.StatusForbidden)
				return
			}
		}
		next(w, r, as)
	}
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func notFound(w http.ResponseWriter, what string) {
	reply(w, http.StatusNotFound, map[string]any{"status": 404, "message": what + " not found"})
}

// number reads a query number, or def when it is missing or not one.
func number(r *http.Request, name string, def int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil || n < 0 {
		return def
	}
	return n
}

func (s *server) userBy(id int) user {
	for _, u := range s.users {
		if u.ID == id {
			return u
		}
	}
	return s.users[0]
}

func (s *server) me(w http.ResponseWriter, _ *http.Request, as user) { reply(w, http.StatusOK, as) }

// mediaOf is a film's mediaInfo, or nil when Seerr has never heard of it.
// The caller holds the lock.
func (s *server) mediaOf(tmdb int, kind string) *mediaInfo {
	st, ok := s.status[tmdb]
	if !ok {
		return nil
	}
	at := s.today.AddDate(0, -2, 0).Format(time.RFC3339)
	return &mediaInfo{ID: tmdb, TmdbID: tmdb, MediaType: kind, Status: st, CreatedAt: at, UpdatedAt: at}
}

// movieResult is one row of search and discover.
func (s *server) movieResult(f film, order int) map[string]any {
	row := map[string]any{
		"id": f.id, "mediaType": "movie", "title": f.title, "originalTitle": f.title,
		"overview": f.overview, "releaseDate": f.date(s.today), "posterPath": f.posterPath(), "backdropPath": nil,
		"adult": f.adult, "video": false, "originalLanguage": "en",
		"popularity": 100 - order, "voteCount": 1000 - order*10, "voteAverage": 7.5, "genreIds": []int{},
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if m := s.mediaOf(f.id, "movie"); m != nil {
		row["mediaInfo"] = m
	}
	return row
}

// paged is the envelope search and discover use.
func paged(w http.ResponseWriter, page, size int, rows []map[string]any) {
	total := len(rows)
	pages := max(1, (total+size-1)/size)
	from := min((page-1)*size, total)
	to := min(from+size, total)
	reply(w, http.StatusOK, map[string]any{"page": page, "totalPages": pages, "totalResults": total, "results": rows[from:to]})
}

// search answers with films, a show and a person mixed, as Seerr does.
func (s *server) search(w http.ResponseWriter, r *http.Request, _ user) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("query")))
	if q == "" {
		reply(w, http.StatusBadRequest, map[string]any{"status": 400, "message": "Missing query"})
		return
	}
	var rows []map[string]any
	for i, f := range films {
		if strings.Contains(strings.ToLower(f.title), q) {
			rows = append(rows, s.movieResult(f, i))
		}
	}
	for _, t := range shows {
		if strings.Contains(strings.ToLower(t.name), q) {
			rows = append(rows, map[string]any{
				"id": t.id, "mediaType": "tv", "name": t.name, "originalName": t.name, "overview": "",
				"firstAirDate": t.started, "posterPath": nil, "backdropPath": nil, "genreIds": []int{},
				"originCountry": []string{"US"}, "originalLanguage": "en", "popularity": 5, "voteCount": 10, "voteAverage": 7.0,
			})
		}
	}
	for _, p := range persons {
		if strings.Contains(strings.ToLower(p.name), q) {
			rows = append(rows, map[string]any{"id": p.id, "mediaType": "person", "name": p.name, "profilePath": nil, "adult": false, "knownFor": []any{}})
		}
	}
	// A show and a person come first when they match, so a reader that takes
	// the first row without looking at its type is caught.
	slices.SortStableFunc(rows, func(a, b map[string]any) int {
		return cmp.Compare(isMovie(a), isMovie(b))
	})
	paged(w, max(1, number(r, "page", 1)), searchPage, rows)
}

func isMovie(row map[string]any) int {
	if row["mediaType"] == "movie" {
		return 1
	}
	return 0
}

// discover is the films by popularity unless a sort is asked for, within the
// release dates asked for.
func (s *server) discover(w http.ResponseWriter, r *http.Request, _ user) {
	q := r.URL.Query()
	gte, lte := q.Get("primaryReleaseDateGte"), q.Get("primaryReleaseDateLte")
	order := map[int]int{}
	list := make([]film, 0, len(films))
	for i, f := range films {
		d := f.date(s.today)
		if (gte != "" && d < gte) || (lte != "" && d > lte) {
			continue
		}
		order[f.id] = i
		list = append(list, f)
	}
	switch q.Get("sortBy") {
	case "primary_release_date.desc":
		slices.SortStableFunc(list, func(a, b film) int { return cmp.Compare(b.date(s.today), a.date(s.today)) })
	case "primary_release_date.asc":
		slices.SortStableFunc(list, func(a, b film) int { return cmp.Compare(a.date(s.today), b.date(s.today)) })
	case "title.asc":
		slices.SortStableFunc(list, func(a, b film) int { return cmp.Compare(a.title, b.title) })
	}
	s.send(w, r, list, order)
}

// upcoming is the films that come out after today, soonest first.
func (s *server) upcoming(w http.ResponseWriter, r *http.Request, _ user) {
	today := s.today.Format(time.DateOnly)
	order := map[int]int{}
	var list []film
	for i, f := range films {
		if f.date(s.today) > today {
			order[f.id] = i
			list = append(list, f)
		}
	}
	slices.SortStableFunc(list, func(a, b film) int { return cmp.Compare(a.date(s.today), b.date(s.today)) })
	s.send(w, r, list, order)
}

func (s *server) send(w http.ResponseWriter, r *http.Request, list []film, order map[int]int) {
	rows := make([]map[string]any, 0, len(list))
	for _, f := range list {
		rows = append(rows, s.movieResult(f, order[f.id]))
	}
	paged(w, max(1, number(r, "page", 1)), searchPage, rows)
}

// movie is the details of one film, with TMDB's release_dates under the name
// releases.
func (s *server) movie(w http.ResponseWriter, r *http.Request, _ user) {
	id, err := strconv.Atoi(r.PathValue("id"))
	f, ok := byID(id)
	if err != nil || !ok {
		notFound(w, "Movie")
		return
	}
	date := f.date(s.today)
	status := "Released"
	if date > s.today.Format(time.DateOnly) {
		status = "Planned"
	}
	body := map[string]any{
		"id": f.id, "adult": f.adult, "title": f.title, "originalTitle": f.title, "overview": f.overview,
		"releaseDate": date, "runtime": f.runtime, "status": status, "posterPath": f.posterPath(), "backdropPath": nil,
		"genres": []any{}, "originalLanguage": "en", "popularity": 50, "voteAverage": 7.5, "voteCount": 500, "video": false,
		"releases": s.releases(f, date),
	}
	s.mu.Lock()
	if m := s.mediaOf(f.id, "movie"); m != nil {
		body["mediaInfo"] = m
	}
	s.mu.Unlock()
	reply(w, http.StatusOK, body)
}

func (s *server) releases(f film, date string) map[string]any {
	at := date + "T00:00:00.000Z"
	entry := func(cert string, kind int) map[string]any {
		return map[string]any{"certification": cert, "iso_639_1": nil, "note": nil, "release_date": at, "type": kind}
	}
	// A UK entry with a different rating comes first, so a reader that takes
	// the first country gets it wrong.
	results := []map[string]any{{"iso_3166_1": "GB", "release_dates": []map[string]any{entry("U", 3)}}}
	if f.usEntry {
		dates := []map[string]any{entry(f.us, 3)}
		if f.usAlso {
			dates = append([]map[string]any{entry("", 1)}, dates...)
		}
		results = append(results, map[string]any{"iso_3166_1": "US", "release_dates": dates})
	} else {
		results = append(results, map[string]any{"iso_3166_1": "FR", "release_dates": []map[string]any{entry("Tous publics", 3)}})
	}
	return map[string]any{"results": results}
}

// page reads take and skip.
func page(r *http.Request) (take, skip int) {
	take = number(r, "take", 10)
	if take < 1 || take > maxTake {
		take = 10
	}
	return take, number(r, "skip", 0)
}

// pageOf is the pageInfo of Seerr's own lists: page comes from skip, and
// results is the total.
func pageOf(take, skip, total int) pageInfo {
	return pageInfo{Page: skip/take + 1, Pages: max(1, (total+take-1)/take), PageSize: take, Results: total}
}

func envelope(w http.ResponseWriter, take, skip, total int, rows any) {
	reply(w, http.StatusOK, map[string]any{"pageInfo": pageOf(take, skip, total), "results": rows})
}

// allowed says whether a query value is one of the list, and answers 400 with
// the list when it is not, as Seerr does. A missing value is fine.
func allowed(w http.ResponseWriter, name, value string, list ...string) bool {
	if value == "" || slices.Contains(list, value) {
		return true
	}
	reply(w, http.StatusBadRequest, map[string]any{"message": name + " must be one of: " + strings.Join(list, ", ")})
	return false
}

// request builds a request as Seerr sends it. The caller holds the lock.
func (s *server) request(k kept) mediaRequest {
	m := s.mediaOf(k.tmdb, k.media)
	if m == nil {
		m = &mediaInfo{TmdbID: k.tmdb, MediaType: k.media}
	}
	by := s.userBy(k.by)
	return mediaRequest{
		ID: k.id, Status: k.status, Media: *m, CreatedAt: k.at.Format(time.RFC3339), UpdatedAt: k.at.Format(time.RFC3339),
		RequestedBy: by, ModifiedBy: &s.users[0], Type: k.media, CanRemove: true, Seasons: []any{},
	}
}

func (s *server) listRequests(w http.ResponseWriter, r *http.Request, _ user) {
	q := r.URL.Query()
	take, skip := page(r)
	if !allowed(w, "sort", q.Get("sort"), "added", "modified") ||
		!allowed(w, "filter", q.Get("filter"), "all", "approved", "available", "pending", "processing", "unavailable", "failed", "deleted", "completed") ||
		!allowed(w, "mediaType", q.Get("mediaType"), "movie", "tv", "all") {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var list []kept
	for _, k := range s.requests {
		if kind := q.Get("mediaType"); kind != "" && kind != "all" && kind != k.media {
			continue
		}
		if by := number(r, "requestedBy", 0); by != 0 && by != k.by {
			continue
		}
		ms := s.status[k.tmdb]
		keep := true
		switch q.Get("filter") {
		case "pending":
			keep = k.status == 1
		case "approved":
			keep = k.status == 2
		case "failed":
			keep = k.status == 4
		case "completed":
			keep = k.status == 5
		case "processing":
			keep = ms == 3
		case "available":
			keep = ms == 5
		case "unavailable":
			keep = ms != 5
		case "deleted":
			keep = ms == 7
		}
		if keep {
			list = append(list, k)
		}
	}
	// Both sorts are by the time the request was made: nothing is modified.
	slices.SortStableFunc(list, func(a, b kept) int {
		if q.Get("sortDirection") == "asc" {
			return cmp.Or(a.at.Compare(b.at), cmp.Compare(a.id, b.id))
		}
		return cmp.Or(b.at.Compare(a.at), cmp.Compare(b.id, a.id))
	})
	rows := make([]mediaRequest, 0, take)
	for _, k := range list[min(skip, len(list)):min(skip+take, len(list))] {
		rows = append(rows, s.request(k))
	}
	reply(w, http.StatusOK, map[string]any{
		"pageInfo":      pageOf(take, skip, len(list)),
		"results":       rows,
		"serviceErrors": map[string]any{"radarr": []any{}, "sonarr": []any{}},
	})
}

// postRequest files a request. Called as the administrator, or as a user who
// holds manage requests, auto approve or auto approve movies, it is approved
// at once and the film becomes processing (media status 3); called as a plain
// user, with X-API-User, it waits for approval (status 1, media status 2).
// userId in the body files it as that person but still approved at once. A
// film that is already asked for or in is a 409.
func (s *server) postRequest(w http.ResponseWriter, r *http.Request, as user) {
	var in struct {
		MediaType string `json:"mediaType"`
		MediaID   int    `json:"mediaId"`
		UserID    *int   `json:"userId"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil || in.MediaType != "movie" || in.MediaID <= 0 {
		reply(w, http.StatusBadRequest, map[string]any{"message": "A movie request needs mediaType movie and a mediaId"})
		return
	}
	if _, ok := byID(in.MediaID); !ok {
		reply(w, http.StatusNotFound, map[string]any{"message": "Movie request failed: not found"})
		return
	}
	by, plain := as, !approvesOwn(as.Permissions)
	if in.UserID != nil && *in.UserID != as.ID {
		if as.Permissions&permAdmin == 0 {
			reply(w, http.StatusForbidden, map[string]any{"message": "You do not have permission to modify the request user."})
			return
		}
		by = s.userBy(*in.UserID)
		if by.ID != *in.UserID {
			reply(w, http.StatusBadRequest, map[string]any{"message": "User not found"})
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if st := s.status[in.MediaID]; st >= 2 && st <= 5 {
		reply(w, http.StatusConflict, map[string]any{"message": "Request for this media already exists."})
		return
	}
	k := kept{id: s.nextID, status: 2, tmdb: in.MediaID, by: by.ID, media: "movie", at: s.now().UTC().Truncate(time.Second)}
	s.status[in.MediaID] = 3
	if plain {
		k.status, s.status[in.MediaID] = 1, 2
	}
	s.nextID++
	s.requests = append(s.requests, k)
	reply(w, http.StatusCreated, s.request(k))
}

// oneRequest is one request with its media, or 404 when there is none.
func (s *server) oneRequest(w http.ResponseWriter, r *http.Request, _ user) {
	id, err := strconv.Atoi(r.PathValue("id"))
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, k := range s.requests {
		if err == nil && k.id == id {
			reply(w, http.StatusOK, s.request(k))
			return
		}
	}
	notFound(w, "Request")
}

// answer approves or declines a request that is waiting. Only the
// administrator may; a request that was already answered is a 409. A declined
// film may be requested again: a new request is filed beside the declined one.
func (s *server) answer(w http.ResponseWriter, r *http.Request, as user) {
	verb := r.PathValue("answer")
	id, err := strconv.Atoi(r.PathValue("id"))
	if verb != "approve" && verb != "decline" && verb != "retry" {
		http.NotFound(w, r)
		return
	}
	if as.Permissions&permAdmin == 0 {
		reply(w, http.StatusForbidden, map[string]any{"status": 403, "error": "You do not have permission to access this endpoint"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.requests {
		k := &s.requests[i]
		if err != nil || k.id != id {
			continue
		}
		if verb == "retry" {
			if k.status != 4 {
				reply(w, http.StatusConflict, map[string]any{"message": "Only failed requests can be retried."})
				return
			}
			k.status, s.status[k.tmdb] = 2, 3
			reply(w, http.StatusOK, s.request(*k))
			return
		}
		if k.status != 1 {
			reply(w, http.StatusConflict, map[string]any{"message": "Only pending requests can be approved or declined."})
			return
		}
		k.status, s.status[k.tmdb] = 2, 3
		if verb == "decline" {
			k.status, s.status[k.tmdb] = 3, 1
		}
		reply(w, http.StatusOK, s.request(*k))
		return
	}
	reply(w, http.StatusNotFound, map[string]any{"message": "Request not found."})
}

func (s *server) listMedia(w http.ResponseWriter, r *http.Request, _ user) {
	take, skip := page(r)
	if !allowed(w, "filter", r.URL.Query().Get("filter"), "all", "available", "partial", "allavailable", "processing", "pending", "deleted") {
		return
	}
	want := map[string]int{"available": 5, "allavailable": 5, "partial": 4, "processing": 3, "pending": 2, "deleted": 7}[r.URL.Query().Get("filter")]
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]int, 0, len(s.status))
	for id, st := range s.status {
		if want == 0 || st == want {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	rows := make([]*mediaInfo, 0, take)
	for _, id := range ids[min(skip, len(ids)):min(skip+take, len(ids))] {
		kind := "movie"
		if id >= 9000 {
			kind = "tv"
		}
		rows = append(rows, s.mediaOf(id, kind))
	}
	envelope(w, take, skip, len(ids), rows)
}

func (s *server) listUsers(w http.ResponseWriter, r *http.Request, _ user) {
	take, skip := page(r)
	s.mu.Lock()
	defer s.mu.Unlock()
	rows := make([]user, 0, len(s.users))
	for _, u := range s.users {
		for _, k := range s.requests {
			if k.by == u.ID {
				u.Requests++
			}
		}
		rows = append(rows, u)
	}
	envelope(w, take, skip, len(rows), rows[min(skip, len(rows)):min(skip+take, len(rows))])
}

// sizes are the widths TMDB serves, which Seerr's proxy checks.
var sizes = []string{"w92", "w154", "w185", "w300", "w342", "w500", "w780", "w1280", "h632", "original"}

// image is the poster proxy, as a real Seerr answers it: no key, a drawn
// picture as image/jpg with a long cache for any film that has a poster, a 400
// for a provider that is not tmdb, and a 500 as JSON for a size TMDB does not
// have or a file nobody has.
func (s *server) image(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("provider") != "tmdb" {
		reply(w, http.StatusBadRequest, map[string]any{"message": "Unknown image provider"})
		return
	}
	file := r.PathValue("file")
	if slices.Contains(sizes, r.PathValue("size")) {
		for _, f := range films {
			if f.poster && strings.TrimPrefix(posterFile(f.id), "/") == file {
				s.draw(w, f.id)
				return
			}
		}
	}
	reply(w, http.StatusInternalServerError, map[string]any{"message": "Image could not be fetched"})
}

func (s *server) draw(w http.ResponseWriter, id int) {
	s.mu.Lock()
	b, ok := s.drawn[id]
	if !ok {
		var err error
		title := ""
		if f, found := byID(id); found {
			title = f.title
		}
		if b, err = movies.DrawPoster(int64(id), title); err != nil {
			s.mu.Unlock()
			reply(w, http.StatusInternalServerError, map[string]any{"message": "Image could not be drawn"})
			return
		}
		s.drawn[id] = b
	}
	s.mu.Unlock()
	w.Header().Set("Content-Type", "image/jpg")
	w.Header().Set("Cache-Control", "public, max-age=31919000")
	_, _ = w.Write(b)
}
