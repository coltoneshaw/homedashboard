package movies

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// How long what is kept stays current, and how long a failure is remembered.
const (
	// detailFor is how long a film's details are trusted before a read asks
	// Seerr again.
	detailFor = 7 * 24 * time.Hour
	// posterFor is how long a poster's bytes are trusted.
	posterFor = 30 * 24 * time.Hour
	// postersPerSync is the most posters one sync fetches ahead; the
	// owner's first wall asked for about 40 at once.
	postersPerSync = 40
	// postersFor is how long one sync spends fetching posters ahead.
	postersFor = time.Minute
	// postersFailInARow is how many failed posters in a row stop a sync's
	// fetching ahead: Seerr's image proxy is likely down.
	postersFailInARow = 3
	// retryAfter is how long to leave Seerr alone after a call for a film
	// or a poster failed, so a broken Seerr is not asked again by every tile.
	retryAfter = 10 * time.Minute
	// maxFailed is the most failures remembered; when full the oldest goes.
	maxFailed = 1024
	// unknownPerMinute is the most Seerr lookups, across all readers, for an
	// id no row is kept for. It is also the bucket's size.
	unknownPerMinute = 30
	// maxPoster is the most bytes of a poster that are kept.
	maxPoster = 2 << 20
)

// posterPath is the path Seerr sends for a poster, as the schema holds it. A
// path that does not match is never put in an address.
var posterPath = regexp.MustCompile(`^/[A-Za-z0-9]{1,64}\.jpg$`)

// What was asked of Seerr, for remembering a failure.
type ask struct {
	what string
	id   int64
}

// Routes are the module's endpoints. Any enrolled screen reads.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("get-movie-film", http.MethodGet, "/movies/films/{id}", "One film", "Movies", auth.CapWall,
		kit.Describe("The film with its description, from what Seerr last said (asked again after 7 days). "+
			"A film the reader may not see answers 404, the same as an id nobody knows, and so does one Seerr "+
			"cannot be asked about when nothing is kept. `state` is what Seerr's requests say once they have been read, else its media status.")),
		s.get)
	poster := kit.Op("get-movie-poster", http.MethodGet, "/movies/films/{id}/poster", "A film's poster", "Movies", auth.CapWall,
		kit.Describe("The poster as a JPEG or a WebP (image/webp), kept from Seerr's image proxy (asked again after 30 days). Carries an ETag "+
			"and answers a conditional request with 304. Any query is ignored. 404 for a film that is unknown or not "+
			"for the reader, one with no poster, and one whose poster could not be fetched (not asked again for 10 minutes)."))
	// Bytes, not a JSON answer: an <img> follows it as a link.
	poster.Responses = map[string]*huma.Response{
		"200": {Description: "The poster", Content: map[string]*huma.MediaType{
			"image/jpeg": {Schema: &huma.Schema{Type: "string", Format: "binary"}},
			"image/webp": {Schema: &huma.Schema{Type: "string", Format: "binary"}},
		}},
		"304": {Description: "The screen's copy is current"},
	}
	poster.Errors = []int{http.StatusNotFound, http.StatusUnprocessableEntity}
	huma.Register(api, poster, s.poster)
	registerShelf(s, api)
	registerAsk(s, api)
	registerAnswer(s, api)
	registerFriday(s, api)
	registerSeerrPeople(s, api)
}

type filmInput struct {
	ID int64 `path:"id" minimum:"1" maximum:"2147483647" doc:"TMDB's id for the film."`
}

type filmOutput struct{ Body wire.FilmDetail }

func (s *Service) get(ctx context.Context, in *filmInput) (*filmOutput, error) {
	f, err := s.visibleFilm(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	stated, err := s.stated(ctx, []Film{f})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &filmOutput{Body: toDetail(stated[0])}, nil
}

// visibleFilm is the film the reader may see, read again from Seerr when its
// details are old. store.ErrNotFound for one the reader may not see, as for
// one nobody knows.
func (s *Service) visibleFilm(ctx context.Context, id int64) (Film, error) {
	f, err := s.film(ctx, id)
	if err != nil {
		return Film{}, err
	}
	ok, err := s.May(ctx, f.Age)
	if err != nil {
		return Film{}, err
	}
	if !ok {
		return Film{}, fmt.Errorf("movies: film %d: %w", id, store.ErrNotFound)
	}
	return f, nil
}

// fresh says a film's details are current.
func (s *Service) fresh(f Film) bool {
	return f.DetailFetchedAt != nil && s.deps.Clock.Now().Sub(*f.DetailFetchedAt) < detailFor
}

// film is a film's details: the kept row when it is current, else what Seerr
// says now. When Seerr cannot be asked the kept row is answered, old as it
// is, and with none it is store.ErrNotFound. Two first reads of one film ask
// Seerr once.
func (s *Service) film(ctx context.Context, id int64) (Film, error) {
	for range 3 {
		kept, err := getFilm(ctx, s.deps.DB, id)
		have := err == nil
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return Film{}, fmt.Errorf("movies: film %d: %w", id, err)
		}
		if have && s.fresh(kept) {
			return kept, nil
		}
		fallback := func() (Film, error) {
			if have {
				return kept, nil
			}
			return Film{}, fmt.Errorf("movies: film %d: %w", id, store.ErrNotFound)
		}
		if s.recentlyFailed(ask{"film", id}) {
			return fallback()
		}
		s.mu.Lock()
		if !have && !s.spendUnknown() {
			s.mu.Unlock()
			return fallback()
		}
		if wait, busy := s.loading[id]; busy {
			if !have {
				s.budget++
			}
			s.mu.Unlock()
			select {
			case <-wait:
				continue
			case <-ctx.Done():
				return Film{}, fmt.Errorf("movies: film %d: %w", id, ctx.Err())
			}
		}
		done := make(chan struct{})
		s.loading[id] = done
		s.mu.Unlock()

		// A leader before us may have stored the row after our first read and
		// left before we took the slot: look again, holding it, before asking.
		f, asked, err := s.ledRead(ctx, id)
		s.mu.Lock()
		delete(s.loading, id)
		if err == nil && !asked && !have {
			s.budget++
		}
		s.mu.Unlock()
		close(done)
		switch {
		case err == nil:
			return f, nil
		case ctx.Err() != nil:
			return Film{}, fmt.Errorf("movies: film %d: %w", id, ctx.Err())
		}
		kit.Log(ctx, s.deps.Log).Warn("movies: could not read a film from seerr", "film", id, "error", why(err))
		s.fail(ask{"film", id})
		return fallback()
	}
	// Others kept leading and failing to leave a row: say what is kept.
	if kept, err := getFilm(ctx, s.deps.DB, id); err == nil {
		return kept, nil
	}
	return Film{}, fmt.Errorf("movies: film %d: %w", id, store.ErrNotFound)
}

// ledRead is the read of a reader that holds the film's slot: the row, when
// it is current by now, and else what Seerr says. asked says Seerr was asked.
func (s *Service) ledRead(ctx context.Context, id int64) (f Film, asked bool, err error) {
	if kept, err := getFilm(ctx, s.deps.DB, id); err == nil && s.fresh(kept) {
		return kept, false, nil
	}
	f, err = s.fetchFilm(ctx, id)
	return f, true, err
}

// readOnce is fetchFilm for a caller that has no use for the answer: it waits
// for a read of the film already in flight rather than asking a second time,
// and does not ask for a film read after since.
func (s *Service) readOnce(ctx context.Context, id int64, since time.Time) error {
	for {
		s.mu.Lock()
		wait, busy := s.loading[id]
		if !busy {
			done := make(chan struct{})
			s.loading[id] = done
			s.mu.Unlock()
			err := s.readLed(ctx, id, since)
			s.mu.Lock()
			delete(s.loading, id)
			s.mu.Unlock()
			close(done)
			return err
		}
		s.mu.Unlock()
		select {
		case <-wait:
			if kept, err := getFilm(ctx, s.deps.DB, id); err == nil && kept.DetailFetchedAt != nil && kept.DetailFetchedAt.After(since) {
				return nil
			}
		case <-ctx.Done():
			return fmt.Errorf("movies: film %d: %w", id, ctx.Err())
		}
	}
}

func (s *Service) readLed(ctx context.Context, id int64, since time.Time) error {
	if kept, err := getFilm(ctx, s.deps.DB, id); err == nil && kept.DetailFetchedAt != nil && kept.DetailFetchedAt.After(since) {
		return nil
	}
	_, err := s.fetchFilm(ctx, id)
	return err
}

func (s *Service) recentlyFailed(a ask) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	at, ok := s.failed[a]
	return ok && s.deps.Clock.Now().Sub(at) < retryAfter
}

func (s *Service) fail(a ask) {
	now := s.deps.Clock.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, have := s.failed[a]; !have && len(s.failed) >= maxFailed {
		var oldest ask
		var oldestAt time.Time
		first := true
		for k, at := range s.failed {
			if first || at.Before(oldestAt) {
				oldest, oldestAt, first = k, at, false
			}
		}
		delete(s.failed, oldest)
	}
	s.failed[a] = now
}

// spendUnknown takes one lookup from the budget for ids with no row, and
// says whether there was one. The caller holds s.mu.
func (s *Service) spendUnknown() bool {
	now := s.deps.Clock.Now()
	if !s.spentAt.IsZero() {
		s.budget = min(unknownPerMinute, s.budget+now.Sub(s.spentAt).Minutes()*unknownPerMinute)
	}
	s.spentAt = now
	if s.budget < 1 {
		return false
	}
	s.budget--
	return true
}

// seerrMovie is the part of Seerr's /movie/{id} that is kept.
type seerrMovie struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	ReleaseDate string  `json:"releaseDate"`
	Runtime     *int    `json:"runtime"`
	Overview    string  `json:"overview"`
	PosterPath  *string `json:"posterPath"`
	Adult       bool    `json:"adult"`
	MediaInfo   *struct {
		Status int `json:"status"`
	} `json:"mediaInfo"`
	Releases struct {
		Results []Country `json:"results"`
	} `json:"releases"`
}

// errNotAFilm is Seerr answering, with something that is not the film asked
// for: Seerr is up, so it is not a reason to keep the last sets.
var errNotAFilm = errors.New("movies: not the film asked for")

// fetchFilm asks Seerr about a film and keeps the answer. An answer that is
// not for this film, or has no usable title, is not kept.
func (s *Service) fetchFilm(ctx context.Context, id int64) (Film, error) {
	conn, err := kit.Connect(ctx, s.deps, SeerrKey)
	if err != nil {
		return Film{}, fmt.Errorf("movies: connect to seerr: %w", err)
	}
	root, err := base(conn)
	if err != nil {
		return Film{}, err
	}
	var m seerrMovie
	if err := conn.JSON(ctx, call(conn, root, "/movie/"+strconv.FormatInt(id, 10)), &m); err != nil {
		return Film{}, fmt.Errorf("movies: ask seerr about film %d: %w", id, refused(err))
	}
	title := strings.TrimSpace(outside.Clip(m.Title, 300))
	if m.ID != id || title == "" {
		return Film{}, fmt.Errorf("movies: seerr's answer for film %d is not a film: %w: %w", id, errNotAFilm, outside.ErrUnreachable)
	}
	now := s.deps.Clock.Now()
	cert, age := AgeOf(m.Releases.Results, m.Adult)
	f := Film{
		ID: id, Title: title, Age: age, Adult: m.Adult, FetchedAt: now, DetailFetchedAt: &now,
	}
	if cert != "" {
		f.Certification = &cert
	}
	if d, err := time.Parse(time.DateOnly, m.ReleaseDate); err == nil {
		f.ReleaseDate = &d
	}
	if m.Runtime != nil && *m.Runtime > 0 {
		f.RuntimeMin = m.Runtime
	}
	if o := strings.TrimSpace(outside.Clip(m.Overview, 2000)); o != "" {
		f.Overview = &o
	}
	if m.PosterPath != nil && posterPath.MatchString(*m.PosterPath) {
		f.PosterPath = m.PosterPath
	}
	if m.MediaInfo != nil && m.MediaInfo.Status >= 0 {
		f.MediaStatus = &m.MediaInfo.Status
	}
	if err := upsertFilm(ctx, s.deps.DB, f); err != nil {
		return Film{}, fmt.Errorf("movies: keep film %d: %w", id, err)
	}
	return f, nil
}

// Seerr's media statuses that matter here.
const (
	statusPending    = 2
	statusProcessing = 3
	statusAvailable  = 5
)

// stateOf is what a film is to the family from Seerr's media status alone:
// 5 is at home, 2 and 3 are on their way, and anything else, including no
// status and a number not known, is available to ask for.
func stateOf(status *int) string {
	if status == nil {
		return "available"
	}
	switch *status {
	case statusAvailable:
		return "home"
	case statusPending, statusProcessing:
		return "coming"
	default:
		return "available"
	}
}

// versionOf is a short name for a poster path, so a screen can tell when the
// poster changed.
func versionOf(path string) string {
	sum := sha256.Sum256([]byte(path))
	return hex.EncodeToString(sum[:])[:8]
}

func toFilm(f Film) wire.Film {
	out := wire.Film{
		ID: f.ID, Title: f.Title, RuntimeMin: f.RuntimeMin, Age: string(f.Age), Certification: f.Certification,
		State: f.State, CanAnswer: f.CanAnswer, CanRetry: f.CanRetry, IsFriday: f.IsFriday,
	}
	if f.AskedBy != 0 {
		by := f.AskedBy
		out.AskedBy = &by
	}
	if f.SeerrStatus != "" {
		st := f.SeerrStatus
		out.SeerrStatus = &st
	}
	if out.State == "" {
		out.State = stateOf(f.MediaStatus)
	}
	if f.ReleaseDate != nil {
		d := f.ReleaseDate.Format(time.DateOnly)
		out.ReleaseDate = &d
	}
	if f.PosterPath != nil {
		v := versionOf(*f.PosterPath)
		out.PosterVersion = &v
	}
	return out
}

func toDetail(f Film) wire.FilmDetail {
	return wire.FilmDetail{Film: toFilm(f), Overview: f.Overview}
}
