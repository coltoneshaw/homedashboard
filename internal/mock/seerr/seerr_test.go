package seerr_test

import (
	"bytes"
	"encoding/json"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
)

var today = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

type stand struct {
	t   *testing.T
	srv *httptest.Server
}

func newStand(t *testing.T) *stand {
	t.Helper()
	srv := httptest.NewServer(seerr.New(func() time.Time { return today }))
	t.Cleanup(srv.Close)
	return &stand{t: t, srv: srv}
}

// do makes a call, with the key unless key is empty, and returns the status
// and the body.
func (s *stand) do(method, path, key string, body any, header ...string) (int, []byte) {
	s.t.Helper()
	var in io.Reader = http.NoBody
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			s.t.Fatal(err)
		}
		in = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(s.t.Context(), method, s.srv.URL+path, in)
	if err != nil {
		s.t.Fatal(err)
	}
	if key != "" {
		req.Header.Set("X-Api-Key", key)
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	resp, err := s.srv.Client().Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		s.t.Fatal(err)
	}
	return resp.StatusCode, raw
}

func (s *stand) get(path string, into any) {
	s.t.Helper()
	status, raw := s.do(http.MethodGet, "/api/v1"+path, seerr.APIKey, nil)
	if status != http.StatusOK {
		s.t.Fatalf("GET %s answered %d: %s", path, status, raw)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		s.t.Fatalf("GET %s: %v: %s", path, err, raw)
	}
}

type row struct {
	ID          int     `json:"id"`
	MediaType   string  `json:"mediaType"`
	Title       string  `json:"title"`
	Name        string  `json:"name"`
	ReleaseDate string  `json:"releaseDate"`
	PosterPath  *string `json:"posterPath"`
	Adult       bool    `json:"adult"`
	MediaInfo   *struct {
		TmdbID int `json:"tmdbId"`
		Status int `json:"status"`
	} `json:"mediaInfo"`
}

type results struct {
	Page         int   `json:"page"`
	TotalPages   int   `json:"totalPages"`
	TotalResults int   `json:"totalResults"`
	Results      []row `json:"results"`
}

type pageInfo struct {
	Page     int `json:"page"`
	Pages    int `json:"pages"`
	PageSize int `json:"pageSize"`
	Results  int `json:"results"`
}

type request struct {
	ID     int `json:"id"`
	Status int `json:"status"`
	Media  struct {
		TmdbID    int    `json:"tmdbId"`
		MediaType string `json:"mediaType"`
		Status    int    `json:"status"`
	} `json:"media"`
	RequestedBy struct {
		ID       int    `json:"id"`
		Username string `json:"username"`
	} `json:"requestedBy"`
}

type requestPage struct {
	PageInfo pageInfo  `json:"pageInfo"`
	Results  []request `json:"results"`
}

// With no key Seerr says 401 and with a wrong one 403.
func TestEveryRouteNeedsTheKeyButTheOpenOnes(t *testing.T) {
	t.Parallel()
	s := newStand(t)
	for _, tc := range []struct {
		name, method, path, key string
		want                    int
	}{
		{"status is public", http.MethodGet, "/api/v1/status", "", http.StatusOK},
		{"posters need no key", http.MethodGet, "/imageproxy/tmdb/t/p/w500/mockposter1001.jpg", "", http.StatusOK},
		{"me without a key", http.MethodGet, "/api/v1/auth/me", "", http.StatusUnauthorized},
		{"me with a wrong key", http.MethodGet, "/api/v1/auth/me", "wrong", http.StatusForbidden},
		{"search", http.MethodGet, "/api/v1/search?query=toy", "wrong", http.StatusForbidden},
		{"approving", http.MethodPost, "/api/v1/request/1/approve", "", http.StatusUnauthorized},
		{"discover", http.MethodGet, "/api/v1/discover/movies", "", http.StatusUnauthorized},
		{"upcoming", http.MethodGet, "/api/v1/discover/movies/upcoming", "", http.StatusUnauthorized},
		{"details", http.MethodGet, "/api/v1/movie/1001", "", http.StatusUnauthorized},
		{"requests", http.MethodGet, "/api/v1/request", "", http.StatusUnauthorized},
		{"asking", http.MethodPost, "/api/v1/request", "", http.StatusUnauthorized},
		{"media", http.MethodGet, "/api/v1/media", "", http.StatusUnauthorized},
		{"users", http.MethodGet, "/api/v1/user", "", http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			status, body := s.do(tc.method, tc.path, tc.key, nil)
			if status != tc.want {
				t.Fatalf("answered %d, want %d", status, tc.want)
			}
			if tc.key != "" && bytes.Contains(body, []byte(tc.key)) {
				t.Errorf("the answer repeats the key")
			}
		})
	}
}

func TestStatusAndMe(t *testing.T) {
	t.Parallel()
	s := newStand(t)
	var st struct {
		Version         string `json:"version"`
		UpdateAvailable bool   `json:"updateAvailable"`
	}
	status, raw := s.do(http.MethodGet, "/api/v1/status", "", nil)
	if err := json.Unmarshal(raw, &st); err != nil || status != http.StatusOK || st.Version == "" {
		t.Fatalf("status: %d %s", status, raw)
	}
	var me map[string]any
	s.get("/auth/me", &me)
	if me["id"] != float64(1) || me["username"] == "" {
		t.Fatalf("me: %v", me)
	}
	if _, has := me["email"]; has {
		t.Error("the stand-in gives out an email")
	}
	if _, has := me["avatar"]; has {
		t.Error("the stand-in gives out an avatar")
	}
}

func TestSearchMixesFilmsShowsAndPeople(t *testing.T) {
	t.Parallel()
	s := newStand(t)
	for _, tc := range []struct {
		query string
		want  map[string]int // media type to count
	}{
		{"toy", map[string]int{"movie": 1, "tv": 1}},
		{"nemo", map[string]int{"movie": 1, "person": 1}},
		{"SHREK", map[string]int{"movie": 1}},
		{"zzzz", map[string]int{}},
	} {
		t.Run(tc.query, func(t *testing.T) {
			t.Parallel()
			var got results
			s.get("/search?query="+url.QueryEscape(tc.query)+"&page=1", &got)
			counts := map[string]int{}
			for _, r := range got.Results {
				counts[r.MediaType]++
			}
			if len(counts) != len(tc.want) || got.TotalResults != len(got.Results) || got.Page != 1 || got.TotalPages != 1 {
				t.Fatalf("%q: %v of %+v", tc.query, counts, got)
			}
			for kind, n := range tc.want {
				if counts[kind] != n {
					t.Errorf("%q: %d of %s, want %d", tc.query, counts[kind], kind, n)
				}
			}
			// A show or a person is first, so taking the first row blindly is wrong.
			if len(got.Results) > 1 && got.Results[0].MediaType == "movie" {
				t.Errorf("the film came first: %+v", got.Results)
			}
		})
	}
	if status, _ := s.do(http.MethodGet, "/api/v1/search", seerr.APIKey, nil); status != http.StatusBadRequest {
		t.Errorf("a search with no query answered %d", status)
	}
}

func TestDiscoverUpcomingAndDates(t *testing.T) {
	t.Parallel()
	s := newStand(t)
	var all results
	s.get("/discover/movies", &all)
	if all.TotalResults != 26 || len(all.Results) != 20 || all.TotalPages != 2 {
		t.Fatalf("discover: %d films on %d pages", all.TotalResults, all.TotalPages)
	}
	var up results
	s.get("/discover/movies/upcoming", &up)
	if len(up.Results) != 6 {
		t.Fatalf("upcoming: %+v", up.Results)
	}
	last := ""
	for _, r := range up.Results {
		if r.ReleaseDate <= today.Format(time.DateOnly) || r.ReleaseDate < last {
			t.Errorf("%s comes out %s, not after today and in order", r.Title, r.ReleaseDate)
		}
		last = r.ReleaseDate
	}
	// The window of the last six weeks: the six films just out.
	from, to := today.AddDate(0, 0, -42).Format(time.DateOnly), today.Format(time.DateOnly)
	var window results
	s.get("/discover/movies?primaryReleaseDateGte="+from+"&primaryReleaseDateLte="+to+"&sortBy=primary_release_date.desc", &window)
	if len(window.Results) != 6 || window.Results[0].Title != "Moana 2" || window.Results[5].Title != "Wicked" {
		t.Fatalf("the window: %+v", window.Results)
	}
}

// Every certification case is there, and the US one is not the first.
func TestEveryCertificationCaseIsPresent(t *testing.T) {
	t.Parallel()
	s := newStand(t)
	type release struct {
		Country string `json:"iso_3166_1"`
		Dates   []struct {
			Certification string `json:"certification"`
			Type          int    `json:"type"`
		} `json:"release_dates"`
	}
	type details struct {
		ID       int     `json:"id"`
		Title    string  `json:"title"`
		Runtime  int     `json:"runtime"`
		Adult    bool    `json:"adult"`
		Poster   *string `json:"posterPath"`
		Releases struct {
			Results []release `json:"results"`
		} `json:"releases"`
	}
	// us is the US certifications in order, or nil with no US entry.
	for _, tc := range []struct {
		id      int
		title   string
		runtime int
		us      []string
		noUS    bool
	}{
		{1001, "Toy Story", 81, []string{"G"}, false},
		{1002, "The Lion King", 88, []string{"G"}, false},
		{1003, "Finding Nemo", 100, []string{"G"}, false},
		{1004, "Shrek", 90, []string{"", "PG"}, false},
		{1005, "The Princess Bride", 98, []string{"PG"}, false},
		{1006, "E.T. the Extra-Terrestrial", 115, []string{"PG"}, false},
		{1007, "Back to the Future", 116, []string{"PG"}, false},
		{1008, "Matilda", 98, []string{"PG"}, false},
		{1009, "Spirited Away", 125, []string{"PG"}, false},
		{1010, "Paddington 2", 103, []string{"PG"}, false},
		{1011, "Coco", 105, []string{"PG"}, false},
		{1012, "Jurassic Park", 127, []string{"PG-13"}, false},
		{1013, "The Avengers", 143, []string{"PG-13"}, false},
		{1014, "Alien", 117, []string{"R"}, false},
		{1101, "The Quiet Lighthouse", 92, []string{"NR"}, false},
		{1102, "Paper Boats", 88, []string{"", ""}, false},
		{1103, "Moonlit Orchard", 101, nil, true},
		{1104, "Midnight Ledger", 118, []string{"NC-17"}, false},
		{1105, "Lantern Parade", 79, []string{"G"}, false},
	} {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			var d details
			s.get("/movie/"+strconv.Itoa(tc.id), &d)
			if d.ID != tc.id || d.Title != tc.title || d.Runtime != tc.runtime {
				t.Fatalf("details: %+v", d)
			}
			var us []string
			found := false
			for _, r := range d.Releases.Results {
				if r.Country == "US" {
					found = true
					for _, rd := range r.Dates {
						us = append(us, rd.Certification)
					}
				}
			}
			if found == tc.noUS || strings.Join(us, "|") != strings.Join(tc.us, "|") {
				t.Errorf("US entry %v (found %v), want %v", us, found, tc.us)
			}
			if len(d.Releases.Results) == 0 || d.Releases.Results[0].Country == "US" {
				t.Errorf("a US entry comes first, or there are no releases at all")
			}
			if (tc.id == 1104) != d.Adult || (tc.id == 1105) != (d.Poster == nil) {
				t.Errorf("adult %v, poster %v", d.Adult, d.Poster)
			}
		})
	}
	if status, _ := s.do(http.MethodGet, "/api/v1/movie/42", seerr.APIKey, nil); status != http.StatusNotFound {
		t.Errorf("an unknown film answered %d", status)
	}
	if status, _ := s.do(http.MethodGet, "/api/v1/movie/abc", seerr.APIKey, nil); status != http.StatusNotFound {
		t.Errorf("a film that is not a number answered %d", status)
	}
}

func TestMediaStatusesAreSpread(t *testing.T) {
	t.Parallel()
	s := newStand(t)
	var all results
	s.get("/discover/movies", &all)
	counts := map[int]int{}
	noInfo := 0
	for _, r := range all.Results {
		if r.MediaInfo == nil {
			noInfo++
			continue
		}
		counts[r.MediaInfo.Status]++
	}
	// Several in, one processing, one pending, one unknown, one number the
	// reader does not know, and some Seerr has never heard of.
	if counts[5] < 4 || counts[3] != 1 || counts[2] != 1 || counts[1] != 1 || counts[9] != 1 || noInfo == 0 {
		t.Fatalf("statuses %v, %d without media", counts, noInfo)
	}

	var media struct {
		PageInfo pageInfo `json:"pageInfo"`
		Results  []struct {
			TmdbID    int    `json:"tmdbId"`
			MediaType string `json:"mediaType"`
			Status    int    `json:"status"`
		} `json:"results"`
	}
	s.get("/media?filter=available&take=5&skip=0", &media)
	if media.PageInfo.Results != counts[5] || media.PageInfo.PageSize != 5 || media.PageInfo.Pages != 2 || len(media.Results) != 5 {
		t.Fatalf("first page: %+v", media.PageInfo)
	}
	s.get("/media?filter=available&take=5&skip=5", &media)
	if media.PageInfo.Page != 2 || len(media.Results) != counts[5]-5 {
		t.Fatalf("second page: %+v, %d rows", media.PageInfo, len(media.Results))
	}
	for _, m := range media.Results {
		if m.Status != 5 || m.MediaType != "movie" {
			t.Errorf("not an available film: %+v", m)
		}
	}
	s.get("/media?take=100", &media)
	shows := 0
	for _, m := range media.Results {
		if m.MediaType == "tv" {
			shows++
		}
	}
	if shows != 1 {
		t.Errorf("%d shows among the media, want one for a reader to leave out", shows)
	}
}

func TestRequestsCoverEveryStatusFromTwoUsers(t *testing.T) {
	t.Parallel()
	s := newStand(t)
	var all requestPage
	s.get("/request?take=100&skip=0&filter=all&mediaType=movie&sort=modified", &all)
	statuses, users := map[int]bool{}, map[string]bool{}
	for _, r := range all.Results {
		statuses[r.Status] = true
		users[r.RequestedBy.Username] = true
		if r.Media.MediaType != "movie" || r.Media.TmdbID == 0 {
			t.Errorf("a request for %+v with mediaType movie asked", r.Media)
		}
	}
	for st := 1; st <= 5; st++ {
		if !statuses[st] {
			t.Errorf("no request with status %d", st)
		}
	}
	if len(users) != 3 || all.PageInfo.Results != 5 || len(all.Results) != 5 {
		t.Fatalf("users %v, %+v", users, all.PageInfo)
	}
	// Newest first, and a show only when asked for.
	for i := 1; i < len(all.Results); i++ {
		if all.Results[i].ID < all.Results[i-1].ID {
			t.Errorf("not newest first: %d after %d", all.Results[i].ID, all.Results[i-1].ID)
		}
	}
	var mixed requestPage
	s.get("/request?take=100&mediaType=all", &mixed)
	if len(mixed.Results) != 6 {
		t.Errorf("all media types: %d requests", len(mixed.Results))
	}
	for _, tc := range []struct {
		query string
		want  int
	}{
		{"filter=pending", 1},
		{"filter=approved&mediaType=movie", 1},
		{"filter=failed", 1},
		{"filter=completed", 1},
		{"filter=available", 1},
		{"take=2&skip=2", 2},
		{"take=2&skip=4", 2},
		{"take=2&skip=40", 0},
		{"requestedBy=2&mediaType=movie", 2},
	} {
		var got requestPage
		s.get("/request?"+tc.query, &got)
		if len(got.Results) != tc.want {
			t.Errorf("%s: %d requests, want %d", tc.query, len(got.Results), tc.want)
		}
	}
	var list struct {
		PageInfo pageInfo         `json:"pageInfo"`
		Results  []map[string]any `json:"results"`
	}
	s.get("/user?take=100&skip=0", &list)
	if list.PageInfo.Results != 6 || len(list.Results) != 6 {
		t.Fatalf("users: %+v", list)
	}
	for _, u := range list.Results {
		if _, has := u["email"]; has {
			t.Error("a user has an email")
		}
		if _, has := u["avatar"]; has {
			t.Error("a user has an avatar")
		}
	}
}

// A request that is filed is kept, and shows in the next read, in the media
// and in the film's own status.
func TestAskingIsKept(t *testing.T) {
	t.Parallel()
	s := newStand(t)
	post := func(body any, header ...string) (int, request, []byte) {
		status, raw := s.do(http.MethodPost, "/api/v1/request", seerr.APIKey, body, header...)
		var made request
		_ = json.Unmarshal(raw, &made)
		return status, made, raw
	}
	for _, tc := range []struct {
		name   string
		body   any
		header []string
		want   int
	}{
		{"a film that is not there", map[string]any{"mediaType": "movie", "mediaId": 5}, nil, http.StatusNotFound},
		{"not a movie", map[string]any{"mediaType": "tv", "mediaId": 1005}, nil, http.StatusBadRequest},
		{"no id", map[string]any{"mediaType": "movie"}, nil, http.StatusBadRequest},
		{"already in", map[string]any{"mediaType": "movie", "mediaId": 1001}, nil, http.StatusConflict},
		{"already asked for", map[string]any{"mediaType": "movie", "mediaId": 1010}, nil, http.StatusConflict},
		{"already asked for, as a plain user", map[string]any{"mediaType": "movie", "mediaId": 1010}, []string{"X-API-User", "2"}, http.StatusConflict},
		{"a user that is not there, in the body", map[string]any{"mediaType": "movie", "mediaId": 1005, "userId": 77}, nil, http.StatusBadRequest},
		{"a user that is not there, in the header", map[string]any{"mediaType": "movie", "mediaId": 1005}, []string{"X-API-User", "77"}, http.StatusForbidden},
		{"another user in the body, as a plain user", map[string]any{"mediaType": "movie", "mediaId": 1005, "userId": 3}, []string{"X-API-User", "2"}, http.StatusForbidden},
	} {
		if status, _, raw := post(tc.body, tc.header...); status != tc.want {
			t.Errorf("%s answered %d, want %d: %s", tc.name, status, tc.want, raw)
		}
	}
	// With no header: approved at once, as the key's own user.
	status, made, raw := post(map[string]any{"mediaType": "movie", "mediaId": 1005, "is4k": false})
	if status != http.StatusCreated || made.ID != 7 || made.Status != 2 || made.Media.TmdbID != 1005 || made.RequestedBy.ID != 1 || made.Media.Status != 3 {
		t.Fatalf("asking: %d %s", status, raw)
	}
	var all requestPage
	s.get("/request?take=100&mediaType=movie", &all)
	if len(all.Results) != 6 || all.Results[0].ID != 7 || all.Results[0].Media.TmdbID != 1005 {
		t.Fatalf("after asking: %+v", all.Results)
	}
	var one results
	s.get("/discover/movies", &one)
	for _, r := range one.Results {
		if r.ID == 1005 && (r.MediaInfo == nil || r.MediaInfo.Status != 3) {
			t.Errorf("the film is %+v after asking", r.MediaInfo)
		}
	}
	// Asked for once.
	if status, _, _ := post(map[string]any{"mediaType": "movie", "mediaId": 1005}); status != http.StatusConflict {
		t.Errorf("asking twice answered %d", status)
	}
	// userId in the body files as that person, still approved at once.
	status, made, raw = post(map[string]any{"mediaType": "movie", "mediaId": 1014, "userId": 2})
	if status != http.StatusCreated || made.RequestedBy.ID != 2 || made.Status != 2 {
		t.Fatalf("asking with userId: %d %s", status, raw)
	}
	// X-API-User of a plain user waits for approval.
	status, made, raw = post(map[string]any{"mediaType": "movie", "mediaId": 1913}, "X-API-User", "3")
	if status != http.StatusNotFound {
		t.Fatalf("a film that is not there as a plain user: %d %s", status, raw)
	}
	status, made, raw = post(map[string]any{"mediaType": "movie", "mediaId": 1103}, "X-API-User", "3")
	if status != http.StatusCreated || made.Status != 1 || made.RequestedBy.ID != 3 || made.Media.Status != 2 {
		t.Fatalf("asking as a plain user: %d %s", status, raw)
	}
	// Only the administrator answers it, once.
	answer := func(id int, verb string, header ...string) (int, request) {
		status, raw := s.do(http.MethodPost, "/api/v1/request/"+strconv.Itoa(id)+"/"+verb, seerr.APIKey, nil, header...)
		var got request
		_ = json.Unmarshal(raw, &got)
		return status, got
	}
	if status, _ := answer(made.ID, "approve", "X-API-User", "3"); status != http.StatusForbidden {
		t.Errorf("a plain user approving answered %d", status)
	}
	if status, got := answer(made.ID, "approve"); status != http.StatusOK || got.Status != 2 || got.Media.Status != 3 {
		t.Errorf("approving: %d %+v", status, got)
	}
	if status, _ := answer(made.ID, "decline"); status != http.StatusConflict {
		t.Errorf("declining after approving answered %d", status)
	}
	if status, _ := answer(999, "approve"); status != http.StatusNotFound {
		t.Errorf("an unknown request answered %d", status)
	}
	status, made, _ = post(map[string]any{"mediaType": "movie", "mediaId": 1104}, "X-API-User", "2")
	if status != http.StatusCreated {
		t.Fatalf("asking again as a plain user: %d", status)
	}
	if status, got := answer(made.ID, "decline"); status != http.StatusOK || got.Status != 3 || got.Media.Status != 1 {
		t.Errorf("declining: %d %+v", status, got)
	}
	// A declined film may be asked for again, as in Seerr: a new request waits
	// beside the declined one. One that waits already is a 409.
	status, again, _ := post(map[string]any{"mediaType": "movie", "mediaId": 1104}, "X-API-User", "2")
	if status != http.StatusCreated || again.ID == made.ID || again.Status != 1 {
		t.Errorf("asking again after a decline: %d %+v", status, again)
	}
	if status, _, _ := post(map[string]any{"mediaType": "movie", "mediaId": 1104}, "X-API-User", "2"); status != http.StatusConflict {
		t.Errorf("asking while it waits answered %d", status)
	}
	if status, raw := s.do(http.MethodGet, "/api/v1/request/"+strconv.Itoa(again.ID), seerr.APIKey, nil); status != http.StatusOK || !strings.Contains(string(raw), `"status":1`) {
		t.Errorf("reading one request: %d %s", status, raw)
	}
	if status, _ := s.do(http.MethodGet, "/api/v1/request/999", seerr.APIKey, nil); status != http.StatusNotFound {
		t.Errorf("reading an unknown request answered %d", status)
	}
}

// X-API-User makes a call as that user, and a user nobody has is a 403.
func TestAsAnotherUser(t *testing.T) {
	t.Parallel()
	s := newStand(t)
	for _, tc := range []struct {
		header string
		want   int
		id     float64
	}{
		{"", http.StatusOK, 1}, {"2", http.StatusOK, 2}, {"3", http.StatusOK, 3}, {"42", http.StatusForbidden, 0}, {"two", http.StatusForbidden, 0},
	} {
		var header []string
		if tc.header != "" {
			header = []string{"X-API-User", tc.header}
		}
		status, raw := s.do(http.MethodGet, "/api/v1/auth/me", seerr.APIKey, nil, header...)
		var me map[string]any
		_ = json.Unmarshal(raw, &me)
		if status != tc.want || me["id"] != nil && me["id"] != tc.id {
			t.Errorf("as %q: %d %s", tc.header, status, raw)
		}
	}
}

// A value Seerr does not list is a 400.
func TestFilterAndSortValuesAreChecked(t *testing.T) {
	t.Parallel()
	s := newStand(t)
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/request?sort=added", http.StatusOK},
		{"/request?sort=modified", http.StatusOK},
		{"/request?sort=popular", http.StatusBadRequest},
		{"/request?filter=declined", http.StatusBadRequest},
		{"/request?filter=completed", http.StatusOK},
		{"/request?mediaType=music", http.StatusBadRequest},
		{"/media?filter=allavailable", http.StatusOK},
		{"/media?filter=partial", http.StatusOK},
		{"/media?filter=completed", http.StatusBadRequest},
	} {
		if status, body := s.do(http.MethodGet, "/api/v1"+tc.path, seerr.APIKey, nil); status != tc.want {
			t.Errorf("%s answered %d, want %d: %s", tc.path, status, tc.want, body)
		}
	}
}

// Every film with a poster has a JPEG under 2 MiB, and the ones without,
// and files nobody has, are a 404.
func TestPostersAreDrawnJPEGs(t *testing.T) {
	t.Parallel()
	s := newStand(t)
	var all results
	s.get("/discover/movies", &all)
	withPoster, without := 0, 0
	for _, r := range all.Results {
		if r.PosterPath == nil {
			without++
			continue
		}
		withPoster++
		status, body := s.do(http.MethodGet, "/imageproxy/tmdb/t/p/w500"+*r.PosterPath, "", nil)
		if status != http.StatusOK || len(body) == 0 || len(body) >= 2<<20 {
			t.Fatalf("%s: %d, %d bytes", r.Title, status, len(body))
		}
		img, err := jpeg.Decode(bytes.NewReader(body))
		if err != nil || img.Bounds().Dx() < 100 || img.Bounds().Dy() <= img.Bounds().Dx() {
			t.Errorf("%s: not a poster-shaped JPEG: %v", r.Title, err)
		}
	}
	if withPoster < 18 || without != 1 {
		t.Fatalf("%d with a poster, %d without", withPoster, without)
	}
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/imageproxy/tmdb/t/p/w500/nothing.jpg", http.StatusInternalServerError},
		{"/imageproxy/tmdb/t/p/w500/mockposter1105.jpg", http.StatusInternalServerError},
		{"/imageproxy/tmdb/t/p/w9999/mockposter1001.jpg", http.StatusInternalServerError},
		{"/imageproxy/tmdb/t/p/original/mockposter1001.jpg", http.StatusOK},
		{"/imageproxy/other/t/p/w500/mockposter1001.jpg", http.StatusBadRequest},
	} {
		if status, _ := s.do(http.MethodGet, tc.path, "", nil); status != tc.want {
			t.Errorf("%s answered %d, want %d", tc.path, status, tc.want)
		}
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, s.srv.URL+"/imageproxy/tmdb/t/p/w500/mockposter1001.jpg", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := s.srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.Header.Get("Content-Type") != "image/jpg" || !strings.Contains(resp.Header.Get("Cache-Control"), "max-age=") {
		t.Errorf("the headers: %v", resp.Header)
	}
	// Different films look different.
	_, one := s.do(http.MethodGet, "/imageproxy/tmdb/t/p/w500/mockposter1001.jpg", "", nil)
	_, two := s.do(http.MethodGet, "/imageproxy/tmdb/t/p/w500/mockposter1002.jpg", "", nil)
	if bytes.Equal(one, two) {
		t.Error("two films have the same poster")
	}
}

// A user who holds one right that approves its own requests is approved at
// once, as in Seerr; the list says so in its permissions.
func TestARequestByAUserWithApprovingRightsIsApprovedAtOnce(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		user        string
		permissions int
		film        int
		status      int
	}{
		{"a plain user", "3", 32, 1005, 1},
		{"manage requests", "4", 16, 1006, 2},
		{"auto approve", "5", 128, 1005, 2},
		{"auto approve movies", "6", 256, 1201, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := newStand(t)
			var list struct {
				Results []struct {
					ID          int `json:"id"`
					Permissions int `json:"permissions"`
				} `json:"results"`
			}
			s.get("/user?take=100&skip=0", &list)
			found := false
			for _, u := range list.Results {
				if strconv.Itoa(u.ID) == tc.user {
					found = u.Permissions&tc.permissions == tc.permissions
				}
			}
			if !found {
				t.Fatalf("user %s lacks %d", tc.user, tc.permissions)
			}
			status, raw := s.do(http.MethodPost, "/api/v1/request", seerr.APIKey,
				map[string]any{"mediaType": "movie", "mediaId": tc.film}, "X-API-User", tc.user)
			var made request
			_ = json.Unmarshal(raw, &made)
			if status != http.StatusCreated || made.Status != tc.status {
				t.Fatalf("%d %s", status, raw)
			}
		})
	}
}
