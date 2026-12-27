package movies

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

const posterCache = "private, max-age=86400"

type posterInput struct {
	ID          int64  `path:"id" minimum:"1" maximum:"2147483647" doc:"TMDB's id for the film."`
	IfNoneMatch string `header:"If-None-Match" doc:"The ETag the screen already has."`
}

type posterOutput struct {
	Status       int
	ContentType  string `header:"Content-Type"`
	ETag         string `header:"ETag"`
	CacheControl string `header:"Cache-Control"`
	NoSniff      string `header:"X-Content-Type-Options"`
	Body         []byte
}

// poster serves a film's poster. The film must be one the reader may see and
// have a poster path of our own row; the bytes are kept from Seerr's image
// proxy. The query string is not read: ?v= is only for the browser's cache.
func (s *Service) poster(ctx context.Context, in *posterInput) (*posterOutput, error) {
	notFound := fmt.Errorf("movies: poster %d: %w", in.ID, store.ErrNotFound)
	// Only a film already kept: a poster is never fetched for an id nobody
	// has asked the film's details of.
	f, err := getFilm(ctx, s.deps.DB, in.ID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, kit.Fail(ctx, s.deps.Log, notFound)
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: poster %d: %w", in.ID, err))
	}
	ok, err := s.May(ctx, f.Age)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if !ok || f.PosterPath == nil || !posterPath.MatchString(*f.PosterPath) {
		return nil, kit.Fail(ctx, s.deps.Log, notFound)
	}
	kept, err := getPoster(ctx, s.deps.DB, in.ID)
	have := err == nil && kept.Path == *f.PosterPath
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: poster %d: %w", in.ID, err))
	}
	if !have || s.deps.Clock.Now().Sub(kept.FetchedAt) >= posterFor {
		got, err := s.fetchPoster(ctx, f)
		switch {
		case err == nil:
			kept = got
		case ctx.Err() != nil:
			return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: poster %d: %w", in.ID, ctx.Err()))
		case !have:
			return nil, kit.Fail(ctx, s.deps.Log, notFound)
		}
		// Otherwise Seerr could not be asked and the old copy, which is
		// within the purge's cap, is served.
	}
	etag := etagOf(kept)
	if matches(in.IfNoneMatch, etag) {
		return &posterOutput{Status: http.StatusNotModified, ETag: etag, CacheControl: posterCache}, nil
	}
	return &posterOutput{
		Status: http.StatusOK, ContentType: posterType(kept.Bytes), ETag: etag, CacheControl: posterCache,
		NoSniff: "nosniff", Body: kept.Bytes,
	}, nil
}

// fetchPoster gets a poster from the configured Seerr's image proxy and keeps
// it. The path is the film's own, from our row, and has been checked against
// the pattern the schema holds. A recent failure is not tried again for ten
// minutes. Only a JPEG or a WebP of at most 2 MiB is kept.
func (s *Service) fetchPoster(ctx context.Context, f Film) (Poster, error) {
	key := ask{"poster", f.ID}
	if s.recentlyFailed(key) {
		return Poster{}, fmt.Errorf("movies: poster %d: failed a moment ago: %w", f.ID, outside.ErrUnreachable)
	}
	got, err := s.downloadPoster(ctx, *f.PosterPath)
	if err != nil {
		if ctx.Err() == nil {
			kit.Log(ctx, s.deps.Log).Warn("movies: could not read a poster from seerr", "film", f.ID, "error", why(err))
			s.fail(key)
		}
		return Poster{}, err
	}
	p := Poster{ID: f.ID, Path: *f.PosterPath, Bytes: got, FetchedAt: s.deps.Clock.Now()}
	if err := putPoster(ctx, s.deps.DB, p); err != nil {
		return Poster{}, fmt.Errorf("movies: keep poster %d: %w", f.ID, err)
	}
	return p, nil
}

func (s *Service) downloadPoster(ctx context.Context, path string) ([]byte, error) {
	conn, err := kit.Connect(ctx, s.deps, SeerrKey)
	if err != nil {
		return nil, fmt.Errorf("movies: connect to seerr: %w", err)
	}
	root, err := base(conn)
	if err != nil {
		return nil, err
	}
	if !posterPath.MatchString(path) {
		return nil, fmt.Errorf("movies: a poster path that is not one: %w", outside.ErrUnreachable)
	}
	// Seerr's image proxy needs no key and none is sent.
	raw, err := conn.Bytes(ctx, outside.Call{
		URL:      root + "/imageproxy/tmdb/t/p/w500" + (&url.URL{Path: path}).EscapedPath(),
		Header:   http.Header{"Accept": {"image/jpeg, image/jpg, image/webp"}},
		SameHost: true,
	})
	if err != nil {
		return nil, fmt.Errorf("movies: fetch poster: %w", posterCause(err))
	}
	// Seerr says image/jpg and sometimes sends a WebP; what counts is the
	// bytes, never the Content-Type header.
	if len(raw) > maxPoster {
		return nil, posterError{fmt.Sprintf("larger than 2 MiB (%d bytes)", len(raw))}
	}
	if posterType(raw) == "" {
		return nil, posterError{fmt.Sprintf("not a JPEG or WebP (%s, %d bytes)", kindOf(raw), len(raw))}
	}
	return raw, nil
}

// posterError is why a poster could not be had, in words for a log line. It
// never holds an address, a path or a key. It is still an unreachable call.
type posterError struct{ words string }

func (f posterError) Error() string { return "movies: seerr's poster: " + f.words }

func (f posterError) Unwrap() error { return outside.ErrUnreachable }

// posterCause names a failed poster call when the client can say why: no
// connection, a redirect it would not follow, an answer past its cap. Any
// other failure is returned as it came.
func posterCause(err error) error {
	status := outside.StatusOf(err)
	switch {
	case errors.Is(err, outside.ErrNoAnswer):
		return posterError{"could not connect"}
	case status >= 300 && status < 400:
		return posterError{"redirected to another host"}
	case errors.Is(err, outside.ErrTooBig):
		return posterError{"larger than 2 MiB (more than 4 MiB)"}
	}
	return err
}

// posterType is the content type of a poster by its first bytes: a JPEG's
// three, or a WebP's full twelve (RIFF, four size bytes, WEBP). It is empty
// for anything else, so a WAV, which is RIFF too, does not pass.
func posterType(raw []byte) string {
	switch {
	case bytes.HasPrefix(raw, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg"
	case len(raw) >= 12 && bytes.HasPrefix(raw, []byte("RIFF")) && bytes.Equal(raw[8:12], []byte("WEBP")):
		return "image/webp"
	}
	return ""
}

// kindOf guesses what an answer that is neither a JPEG nor a WebP is from its first bytes.
func kindOf(raw []byte) string {
	head := bytes.ToLower(bytes.TrimSpace(raw[:min(len(raw), 64)]))
	switch {
	case bytes.HasPrefix(raw, []byte("\x89PNG")):
		return "png"
	case bytes.HasPrefix(raw, []byte("GIF8")):
		return "gif"
	case bytes.HasPrefix(head, []byte("<!doctype html")), bytes.HasPrefix(head, []byte("<html")):
		return "html"
	case bytes.HasPrefix(head, []byte("{")), bytes.HasPrefix(head, []byte("[")):
		return "json"
	}
	return "other"
}

// etagOf names one kept poster: its path, when it was fetched and its bytes,
// so other bytes never share an ETag.
func etagOf(p Poster) string {
	body := sha256.Sum256(p.Bytes)
	sum := sha256.Sum256([]byte(p.Path + "@" + strconv.FormatInt(p.FetchedAt.UnixNano(), 10) + "@" + hex.EncodeToString(body[:])))
	return `"` + hex.EncodeToString(sum[:])[:20] + `"`
}

// matches reports whether an If-None-Match header names the etag: one of a
// list, weak or strong, or `*`.
func matches(header, etag string) bool {
	for _, each := range strings.Split(header, ",") {
		each = strings.TrimPrefix(strings.TrimSpace(each), "W/")
		if each == "*" || each == etag {
			return true
		}
	}
	return false
}

// keepPosters fetches, one after another, the posters of the films the
// Movies screens open with that have none fresh, so a first open finds them.
// It is bounded so as to be polite to Seerr: at most postersPerSync a run,
// within postersFor, and it stops after postersFailInARow failures in a row.
// The rest wait for the next run or for someone to open them. A poster never
// fails the sync. It says how many it kept.
func (s *Service) keepPosters(ctx context.Context) int {
	due, err := postersDue(ctx, s.deps.DB, s.deps.Clock.Now().Add(-posterFor))
	if err == nil {
		due = due[:min(len(due), postersPerSync)]
	}
	var films []Film
	if err == nil {
		films, err = getFilms(ctx, s.deps.DB, due)
	}
	if err != nil {
		kit.Log(ctx, s.deps.Log).Warn("movies: could not list posters to keep", "error", err)
		return 0
	}
	ctx, cancel := context.WithTimeout(ctx, postersFor)
	defer cancel()
	kept, failed := 0, 0
	for i := range films {
		f := &films[i]
		if failed >= postersFailInARow || ctx.Err() != nil {
			break
		}
		if f.PosterPath == nil || !posterPath.MatchString(*f.PosterPath) {
			continue
		}
		if _, err := s.fetchPoster(ctx, *f); err != nil {
			failed++
			continue
		}
		kept++
		failed = 0
	}
	return kept
}
