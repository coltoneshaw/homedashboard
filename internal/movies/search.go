package movies

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What search may ask of Seerr, and so of TMDB. Search has its own allowance:
// it does not spend the budget for ids no row is kept for.
const (
	// searchMax is the most films a search answers, and the most it reads.
	searchMax = 10
	// searchPerMinute is the most searches the house makes in a minute, and
	// the bucket's size. A search answered from what is kept does not count.
	searchPerMinute = 20
	// searchSpacing is the wait between one reader's searches.
	searchSpacing = time.Second
	// searchFor is how long the same search is answered from our rows.
	searchFor = 60 * time.Second
	// searchRemembered is the most searches kept for that, and readers kept
	// for spacing.
	searchRemembered = 256
	// searchDetails is how many film details one search reads at once.
	searchDetails = 4
	// searchLocal is the most kept films looked at when Seerr cannot be
	// asked, before the reader's cut.
	searchLocal = 200
)

// searchState is the allowance and the answers search keeps, in memory: a
// restart forgets them, which at worst asks Seerr again.
type searchState struct {
	mu      sync.Mutex
	tokens  float64
	at      time.Time
	readers map[string]time.Time
	answers map[string]searchAnswer
}

// searchAnswer is the films a search found, in Seerr's order, before any
// reader's cut, and when Seerr said so.
type searchAnswer struct {
	ids []int64
	at  time.Time
}

// allow spends one search from the allowance, and says whether there was one:
// the house has searchPerMinute a minute, refilling steadily, and a reader
// waits searchSpacing between searches. A refusal spends nothing.
func (st *searchState) allow(now time.Time, reader string) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.at.IsZero() {
		st.tokens = searchPerMinute
	} else if now.After(st.at) {
		st.tokens = min(searchPerMinute, st.tokens+now.Sub(st.at).Minutes()*searchPerMinute)
	}
	st.at = now
	if last, ok := st.readers[reader]; ok && now.Sub(last) < searchSpacing {
		return false
	}
	if st.tokens < 1 {
		return false
	}
	st.tokens--
	if st.readers == nil {
		st.readers = map[string]time.Time{}
	}
	if len(st.readers) >= searchRemembered {
		for k, at := range st.readers {
			if now.Sub(at) >= searchSpacing {
				delete(st.readers, k)
			}
		}
	}
	st.readers[reader] = now
	return true
}

// recall is the answer to this search if it was made inside searchFor.
func (st *searchState) recall(now time.Time, q string) (searchAnswer, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	a, ok := st.answers[q]
	if !ok || now.Sub(a.at) >= searchFor {
		return searchAnswer{}, false
	}
	return a, true
}

// remember keeps an answer for searchFor, dropping the old ones first.
func (st *searchState) remember(now time.Time, q string, a searchAnswer) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.answers == nil {
		st.answers = map[string]searchAnswer{}
	}
	if len(st.answers) >= searchRemembered {
		for k, old := range st.answers {
			if now.Sub(old.at) >= searchFor {
				delete(st.answers, k)
			}
		}
		if len(st.answers) >= searchRemembered {
			clear(st.answers)
		}
	}
	st.answers[q] = a
}

// readerKey is who is searching, for the wait between one reader's searches.
func readerKey(p auth.Principal) string {
	return fmt.Sprintf("%s/%d/%d", p.Kind, p.DeviceID, p.PersonID)
}

// searchText is what was typed, trimmed, or false when it is not a search:
// empty, over 80 characters, or holding a control character.
func searchText(raw string) (string, bool) {
	q := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(q)
	if n < 1 || n > 80 || !utf8.ValidString(q) || strings.IndexFunc(q, unicode.IsControl) >= 0 {
		return "", false
	}
	return q, true
}

// find answers a search: Seerr's films that match, movies only, kept as rows
// and cut to what the reader may see.
//
// Every row is written the way the Sync writes a list, so a film nobody has
// read the details of is for grown-ups, and a known age is never taken away.
// The details of films with none yet are read first (at most searchMax, four
// at a time), so a kid finds a G film by its title; one Seerr cannot detail
// stays grown-ups and is cut for a kid. The cut comes before the limit, and
// nothing about what was cut is answered but `kept`.
//
// When Seerr is not set up or does not answer, the answer is the kept films
// whose title contains the text, never an error.
func (s *Service) find(ctx context.Context, in *shelfInput) (*shelfOutput, error) {
	q, ok := searchText(in.Q)
	if !ok {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("Search for 1 to 80 characters, with no control characters."))
	}
	now := s.deps.Clock.Now()
	key := strings.ToLower(q)
	answer, cached := s.search.recall(now, key)
	if !cached {
		if !s.search.allow(now, readerKey(auth.From(ctx))) {
			return nil, kit.Fail(ctx, s.deps.Log, kit.TryLater("Too many searches. Try again in a moment."))
		}
		ids, err := s.askSeerr(ctx, q, now)
		switch {
		case err == nil:
			answer = searchAnswer{ids: ids, at: now}
			s.search.remember(now, key, answer)
			cached = true
		case ctx.Err() != nil:
			return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: search: %w", ctx.Err()))
		default:
			kit.Log(ctx, s.deps.Log).Warn("movies: search could not ask seerr", "error", why(err))
		}
	}

	var films []Film
	var err error
	var at *time.Time
	if cached {
		films, err = getFilms(ctx, s.deps.DB, answer.ids)
		at = &answer.at
	} else {
		films, err = titled(ctx, s.deps.DB, q)
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: search: %w", err))
	}
	films, kept, err := Visible(ctx, s, films, func(f Film) Age { return f.Age })
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	films = slices.Clip(films[:min(len(films), in.Limit, searchMax)])
	if films, err = s.stated(ctx, films); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := wire.FilmList{Films: make([]wire.Film, 0, len(films)), Kept: kept, SyncedAt: at}
	for i := range films {
		out.Films = append(out.Films, toFilm(films[i]))
	}
	return &shelfOutput{Body: out}, nil
}

// askSeerr searches Seerr, keeps the first searchMax films it found, reads
// the details of those never read, and says their ids in Seerr's order.
func (s *Service) askSeerr(ctx context.Context, q string, now time.Time) ([]int64, error) {
	conn, err := kit.Connect(ctx, s.deps, SeerrKey)
	if err != nil {
		return nil, fmt.Errorf("movies: connect to seerr: %w", err)
	}
	root, err := base(conn)
	if err != nil {
		return nil, err
	}
	// Seerr reads a plus as a plus, so a space is %20.
	query := "?page=1&query=" + strings.ReplaceAll(url.QueryEscape(q), "+", "%20")
	var p seerrPage
	if err := conn.JSON(ctx, call(conn, root, "/search"+query), &p); err != nil {
		return nil, fmt.Errorf("movies: search seerr: %w", refused(err))
	}
	ids := make([]int64, 0, searchMax)
	for _, r := range p.Results {
		if len(ids) >= searchMax {
			break
		}
		if r.MediaType != "movie" {
			continue
		}
		f, ok := s.filmOf(ctx, r, now)
		if !ok || slices.Contains(ids, f.ID) {
			continue
		}
		if err := upsertFilm(ctx, s.deps.DB, f); err != nil {
			return nil, fmt.Errorf("movies: keep film %d: %w", f.ID, err)
		}
		ids = append(ids, f.ID)
	}

	// Only films never detailed: a read film is not asked about again.
	unread, err := staleDetailIDs(ctx, s.deps.DB, ids, time.Time{}, searchMax, nil)
	if err != nil {
		return nil, fmt.Errorf("movies: pick films to read: %w", err)
	}
	var wg sync.WaitGroup
	gate := make(chan struct{}, searchDetails)
	for _, id := range unread {
		wg.Add(1)
		gate <- struct{}{}
		go func() {
			defer func() { <-gate; wg.Done() }()
			if _, err := s.fetchFilm(ctx, id); err != nil {
				// It stays for grown-ups, and does not hold up the rest.
				kit.Log(ctx, s.deps.Log).Warn("movies: could not read a found film from seerr", "film", id, "error", why(err))
			}
		}()
	}
	wg.Wait()
	return ids, nil
}

// titled is the kept films whose title contains q, ignoring case, by title,
// before any reader's cut.
func titled(ctx context.Context, q store.Querier, text string) ([]Film, error) {
	return store.QueryAll(ctx, q, "find movie films by title", scanFilm,
		`SELECT `+filmColumns+` FROM movie_films
         WHERE strpos(lower(title), lower($1)) > 0 ORDER BY title, tmdb_key LIMIT $2`, text, searchLocal)
}
