package movies

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What the New releases shelf reads, and how much of it. Every number here is
// a promise to Seerr, and through it to TMDB, not to read more.
const (
	// syncEvery is how often the New releases shelf is read. The Sync itself
	// runs every mirrorEvery and leaves the shelf alone until it is due.
	syncEvery = 6 * time.Hour
	// outWithin is how far back a film counts as just out.
	outWithin = 42 * 24 * time.Hour
	// listPages is how many pages of each list are read: 20 films a page,
	// so at most 4 list calls a run.
	listPages = 2
	// shelfMax is the most films on the shelf. Films just out come first,
	// by popularity, then the ones coming, soonest first.
	shelfMax = 40
	// detailsPerRun is the most film details read in one run, for films never
	// read or not read for detailEvery, never-read first.
	detailsPerRun = 20
	// detailEvery is how often a shelf film's details are read again, so
	// that every film kept for the shelf is refreshed well inside the 150
	// days it may be kept.
	detailEvery = 30 * 24 * time.Hour
)

// seerrRow is one film as Seerr's lists and its search send it.
type seerrRow struct {
	ID          int64   `json:"id"`
	MediaType   string  `json:"mediaType"`
	Title       string  `json:"title"`
	ReleaseDate string  `json:"releaseDate"`
	Overview    string  `json:"overview"`
	PosterPath  *string `json:"posterPath"`
	Adult       bool    `json:"adult"`
	MediaInfo   *struct {
		Status int `json:"status"`
	} `json:"mediaInfo"`
}

// seerrPage is one page of Seerr's discover lists and search.
type seerrPage struct {
	TotalPages int        `json:"totalPages"`
	Results    []seerrRow `json:"results"`
}

// filmOf is the row a list or a search sends, as a film row with no detail:
// its age is Grown-ups until a detail read says more, and writing it never
// takes a known age away (upsertFilm). ok is false for a row that cannot be
// kept: no usable id or title, or text Postgres refuses, which would fail the
// whole write, so that one film is left out and its id logged.
func (s *Service) filmOf(ctx context.Context, r seerrRow, now time.Time) (Film, bool) {
	title := strings.TrimSpace(outside.Clip(r.Title, 300))
	if r.ID <= 0 || r.ID > 2147483647 || title == "" {
		return Film{}, false
	}
	if !textOK(r.Title) || !textOK(r.Overview) {
		kit.Log(ctx, s.deps.Log).Warn("movies: left out a film from seerr for bad text", "film", r.ID)
		return Film{}, false
	}
	f := Film{ID: r.ID, Title: title, Adult: r.Adult, Age: AgeGrownUps, FetchedAt: now}
	if d, err := time.Parse(time.DateOnly, r.ReleaseDate); err == nil {
		f.ReleaseDate = &d
	}
	if o := strings.TrimSpace(outside.Clip(r.Overview, 2000)); o != "" {
		f.Overview = &o
	}
	if r.PosterPath != nil && posterPath.MatchString(*r.PosterPath) {
		f.PosterPath = r.PosterPath
	}
	if r.MediaInfo != nil && r.MediaInfo.Status >= 0 {
		st := r.MediaInfo.Status
		f.MediaStatus = &st
	}
	return f, true
}

// list reads up to listPages pages of one of Seerr's discover lists.
func (s *Service) list(ctx context.Context, conn *outside.Conn, root, path string, query url.Values, now time.Time) ([]Film, error) {
	var films []Film
	for page := 1; page <= listPages; page++ {
		query.Set("page", strconv.Itoa(page))
		var p seerrPage
		if err := conn.JSON(ctx, call(conn, root, path+"?"+query.Encode()), &p); err != nil {
			return nil, fmt.Errorf("movies: read seerr's list %s: %w", path, refused(err))
		}
		for _, r := range p.Results {
			if f, ok := s.filmOf(ctx, r, now); ok {
				films = append(films, f)
			}
		}
		if page >= p.TotalPages {
			break
		}
	}
	return films, nil
}

// plainText is kit.PlainTextMax, kept only for mirror.go, which an open pull
// request is changing; ask.go calls the kit directly.
func plainText(s string, limit int) string { return kit.PlainTextMax(s, limit) }

// textOK is whether Postgres will keep this text: valid UTF-8 and no NUL.
func textOK(s string) bool { return utf8.ValidString(s) && !strings.ContainsRune(s, 0) }

// pull is the Sync. It first clears the films a seed wrote, so a real
// Seerr never shows one beside its own. Each run reads Seerr's requests and keeps which films are
// at home, on their way, waiting and declined (pullMirror); when the shelf is
// six hours old it also reads what is just out and what is coming
// (pullShelf). A run that fails anywhere leaves what it had as it was. Last
// it keeps the posters those films show (keepPosters).
func (s *Service) pull(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
	report, err := s.pullFilms(ctx, conn)
	if err != nil {
		return home.SyncReport{}, err
	}
	if kept := s.keepPosters(ctx); kept > 0 {
		report.Summary += fmt.Sprintf(" %d posters kept.", kept)
	}
	return report, nil
}

// pullFilms reads the requests and the library, and the shelf when it is due.
func (s *Service) pullFilms(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
	root, err := base(conn)
	if err != nil {
		return home.SyncReport{}, err
	}
	if err := deleteSampleFilms(ctx, s.deps.DB); err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: clear seeded films: %w", err)
	}
	now := s.deps.Clock.Now()
	report, err := s.pullMirror(ctx, conn, root, now)
	if err != nil {
		return home.SyncReport{}, err
	}
	at, err := shelfTime(ctx, s.deps.DB, shelfNew)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: read when the shelf was read: %w", err)
	}
	seeded, err := seededOn(ctx, s.deps.DB, shelfNew)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: check for seeded films: %w", err)
	}
	if at != nil && !seeded && now.Sub(*at) < syncEvery-time.Minute {
		return report, nil
	}
	shelf, err := s.pullShelf(ctx, conn, root, now)
	if err != nil {
		return home.SyncReport{}, err
	}
	return home.SyncReport{
		Fetched: report.Fetched + shelf.Fetched,
		Changed: report.Changed + shelf.Changed,
		Summary: report.Summary + " " + shelf.Summary,
	}, nil
}

// pullShelf reads what is just out and what is coming, keeps each film,
// reads the details of the ones not yet known, and only then makes the shelf
// what it read.
func (s *Service) pullShelf(ctx context.Context, conn *outside.Conn, root string, now time.Time) (home.SyncReport, error) {
	today := now.UTC()
	out := url.Values{
		"primaryReleaseDateGte": {today.Add(-outWithin).Format(time.DateOnly)},
		"primaryReleaseDateLte": {today.Format(time.DateOnly)},
		"sortBy":                {"popularity.desc"},
	}
	justOut, err := s.list(ctx, conn, root, "/discover/movies", out, now)
	if err != nil {
		return home.SyncReport{}, err
	}
	coming, err := s.list(ctx, conn, root, "/discover/movies/upcoming", url.Values{}, now)
	if err != nil {
		return home.SyncReport{}, err
	}

	var shelf []Film
	seen := map[int64]bool{}
	all := slices.Concat(justOut, coming)
	for i := range all {
		f := all[i]
		if seen[f.ID] || len(shelf) >= shelfMax {
			continue
		}
		seen[f.ID] = true
		shelf = append(shelf, f)
	}
	ids := make([]int64, 0, len(shelf))
	for i := range shelf {
		f := shelf[i]
		if err := upsertFilm(ctx, s.deps.DB, f); err != nil {
			return home.SyncReport{}, fmt.Errorf("movies: keep film %d: %w", f.ID, err)
		}
		ids = append(ids, f.ID)
	}

	// Lists carry no certification: read the details of films not yet known.
	stale, err := staleDetailIDs(ctx, s.deps.DB, ids, now.Add(-detailEvery), detailsPerRun, nil)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: pick films to read: %w", err)
	}
	read := 0
	var lastErr error
	for _, id := range stale {
		if err := s.readOnce(ctx, id, now.Add(-detailEvery)); err != nil {
			// One film Seerr cannot detail stays unrated, so it is for
			// grown-ups, and does not hold up the rest.
			kit.Log(ctx, s.deps.Log).Warn("movies: could not read a shelf film from seerr", "film", id, "error", why(err))
			lastErr = err
			continue
		}
		read++
	}
	if read == 0 && lastErr != nil {
		// Nothing came back at all: Seerr is down. Keep the last shelf.
		return home.SyncReport{}, lastErr
	}

	// Seeded films are not Seerr's: once a real read has made the shelf,
	// those that did not make it are gone, in the same step.
	changed, err := swapShelf(ctx, s.deps.DB, shelfNew, ids, now)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: keep the shelf: %w", err)
	}
	report := home.SyncReport{
		Fetched: len(justOut) + len(coming),
		Summary: fmt.Sprintf("%d films on New releases, %d read in full.", len(ids), read),
	}
	if changed {
		report.Changed = len(ids)
	}
	return report, nil
}

type shelfInput struct {
	Shelf string `query:"shelf" enum:"new,home,coming,waiting,friday" doc:"Which shelf: new (films just out and coming soon), home (ready to watch), coming (on their way) or waiting (asked for, waiting for a yes in Seerr) or friday (the films a Friday pick accepts: at home, not Grown-ups, for this reader; no search)."`
	Limit int    `query:"limit" minimum:"1" maximum:"100" default:"20" doc:"How many films, at most, after the ones the reader may not see are left out. A search answers 10 at most."`
	Q     string `query:"q" doc:"Search Seerr for films by title instead of reading the shelf: 1 to 80 characters once trimmed, no control characters."`
}

type shelfOutput struct{ Body wire.FilmList }

func registerShelf(s *Service, api huma.API) {
	huma.Register(api, kit.Op("list-movie-films", http.MethodGet, "/movies/films", "A shelf of films", "Movies", auth.CapWall,
		kit.Describe("A shelf as Seerr last said it. `new` (the default) is New releases, read every 6 hours: films just "+
			"out by popularity, then films coming soon. `home` is what is ready to watch (by title, read every hour), "+
			"`coming` what is approved or being fetched, with what Seerr could not get answered apart in `failed`, and `waiting` what is asked for and waits for a yes in Seerr; "+
			"those two are read every 5 minutes, newest change first. A film's `state` says which. Only films the reader may see are sent, "+
			"cut before the limit, and `kept` says some were left out. `syncedAt` is when it was read, and is left out with an empty list when Seerr is not set up or "+
			"was never read. When Seerr cannot be reached the last shelf is still answered. With `q` it is a search "+
			"of Seerr's films by title instead: at most 10 films, in Seerr's order, only those the reader may see, "+
			"`syncedAt` is when Seerr answered, and when it cannot be asked the films already kept whose title "+
			"contains `q` are answered. Search has its own allowance, shared by the house, and a short wait between "+
			"one reader's searches: past it the answer is 429.")),
		s.shelf)
}

func (s *Service) shelf(ctx context.Context, in *shelfInput) (*shelfOutput, error) {
	if in.Q != "" && in.Shelf == shelfFriday {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("The Friday list has no search."))
	}
	if in.Q != "" {
		return s.find(ctx, in)
	}
	var films []Film
	var at *time.Time
	var err error
	if in.Shelf == shelfFriday {
		return s.fridayList(ctx, in.Limit)
	}
	if in.Shelf == "" || in.Shelf == shelfNew {
		films, at, err = shelfFilms(ctx, s.deps.DB, shelfNew)
	} else {
		films, at, err = mirrorShelf(ctx, s.deps.DB, in.Shelf)
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: read the shelf: %w", err))
	}
	films, kept, err := Visible(ctx, s, films, func(f Film) Age { return f.Age })
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if films, err = s.stated(ctx, films); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// On the coming shelf, what Seerr could not get is answered apart: it is
	// not on its way.
	var failed []Film
	if in.Shelf == stateComing {
		films, failed = splitFailed(films)
	}
	films = slices.Clip(films[:min(len(films), in.Limit)])
	failed = failed[:min(len(failed), in.Limit)]
	out := wire.FilmList{Films: make([]wire.Film, 0, len(films)), Kept: kept, SyncedAt: at}
	for i := range films {
		out.Films = append(out.Films, toFilm(films[i]))
	}
	for i := range failed {
		out.Failed = append(out.Failed, toFilm(failed[i]))
	}
	return &shelfOutput{Body: out}, nil
}

// splitFailed parts films into those Seerr is getting and those it could not
// get, each in the order given.
func splitFailed(films []Film) (coming, failed []Film) {
	coming = make([]Film, 0, len(films))
	for i := range films {
		if films[i].SeerrStatus == seerrFailed {
			failed = append(failed, films[i])
		} else {
			coming = append(coming, films[i])
		}
	}
	return coming, failed
}

// fridayList answers the picker's shelf: what canPick accepts, so a screen
// draws no rule of its own. kept is never set: the list is for picking.
func (s *Service) fridayList(ctx context.Context, limit int) (*shelfOutput, error) {
	films, at, err := s.fridayShelf(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: read the friday list: %w", err))
	}
	films = films[:min(len(films), limit)]
	out := wire.FilmList{Films: make([]wire.Film, 0, len(films)), SyncedAt: at}
	for i := range films {
		out.Films = append(out.Films, toFilm(films[i]))
	}
	return &shelfOutput{Body: out}, nil
}
