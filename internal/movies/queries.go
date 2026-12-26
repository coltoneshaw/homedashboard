package movies

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Film is one row of movie_films: what is remembered of a film from Seerr.
type Film struct {
	ID              int64
	Title           string
	ReleaseDate     *time.Time
	RuntimeMin      *int
	Certification   *string
	Age             Age
	Adult           bool
	Overview        *string
	PosterPath      *string
	FetchedAt       time.Time
	DetailFetchedAt *time.Time
	IsSample        bool
	// MediaStatus is Seerr's media status at the last detail read; nil when
	// Seerr sent no mediaInfo.
	MediaStatus *int
	// State and AskedByName are what Seerr's requests say of the film, filled
	// in for a reader by stated; empty when nothing was read.
	State       string
	AskedByName *string
	SeerrStatus string
	// CanAnswer is set by stated: the film waits and this reader may be offered
	// yes and not this one.
	CanAnswer bool
	// CanRetry is set by stated: Seerr could not get the film and this reader
	// is a parent, the only reader told so, who may ask Seerr again.
	CanRetry bool
	// AskedBy is the person who asked at the wall, 0 for a film asked for
	// elsewhere or by a bare wall.
	AskedBy int64
	// IsFriday is set by stated: the film is this Friday's pick and the
	// reader may see it.
	IsFriday bool
}

const filmColumns = `tmdb_key, title, release_date, runtime_min, certification, age, adult, overview, poster_path, fetched_at, detail_fetched_at, is_sample, media_status`

func scanFilm(row store.Row) (Film, error) {
	var f Film
	err := row.Scan(&f.ID, &f.Title, &f.ReleaseDate, &f.RuntimeMin, &f.Certification, &f.Age, &f.Adult,
		&f.Overview, &f.PosterPath, &f.FetchedAt, &f.DetailFetchedAt, &f.IsSample, &f.MediaStatus)
	return f, err
}

// upsertFilm writes a film. A write that carries no detail (DetailFetchedAt
// nil: a list or a search, which has no running time or certification) keeps
// what an earlier detail read found, so a list never makes a rated film
// unrated again. A film flagged adult is for grown-ups whatever its age
// says. Seerr's media status is the exception: a list carries it, so a write
// that has one takes it, and only a list that sent none keeps the old one.
func upsertFilm(ctx context.Context, q store.Querier, f Film) error {
	if f.Adult {
		f.Age = AgeGrownUps
	}
	return store.Exec(ctx, q, "upsert movie film", `
INSERT INTO movie_films (`+filmColumns+`)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
ON CONFLICT (tmdb_key) DO UPDATE SET
    title = EXCLUDED.title,
    release_date = EXCLUDED.release_date,
    runtime_min = CASE WHEN EXCLUDED.detail_fetched_at IS NULL THEN movie_films.runtime_min ELSE EXCLUDED.runtime_min END,
    certification = CASE WHEN EXCLUDED.detail_fetched_at IS NULL THEN movie_films.certification ELSE EXCLUDED.certification END,
    age = CASE WHEN EXCLUDED.adult THEN 'grownUps'
               WHEN EXCLUDED.detail_fetched_at IS NULL THEN movie_films.age ELSE EXCLUDED.age END,
    adult = EXCLUDED.adult,
    overview = EXCLUDED.overview,
    poster_path = EXCLUDED.poster_path,
    fetched_at = EXCLUDED.fetched_at,
    detail_fetched_at = COALESCE(EXCLUDED.detail_fetched_at, movie_films.detail_fetched_at),
    is_sample = EXCLUDED.is_sample,
    media_status = CASE WHEN EXCLUDED.detail_fetched_at IS NULL THEN COALESCE(EXCLUDED.media_status, movie_films.media_status) ELSE EXCLUDED.media_status END`,
		f.ID, f.Title, f.ReleaseDate, f.RuntimeMin, f.Certification, f.Age, f.Adult,
		f.Overview, f.PosterPath, f.FetchedAt, f.DetailFetchedAt, f.IsSample, f.MediaStatus)
}

// getFilm reads one film. store.ErrNotFound when it is not kept.
func getFilm(ctx context.Context, q store.Querier, id int64) (Film, error) {
	return store.QueryOne(ctx, q, "get movie film", scanFilm,
		`SELECT `+filmColumns+` FROM movie_films WHERE tmdb_key = $1`, id)
}

// getFilms reads the films kept among these ids, in the order asked. An id
// that is not kept is left out.
func getFilms(ctx context.Context, q store.Querier, ids []int64) ([]Film, error) {
	return store.QueryAll(ctx, q, "get movie films", scanFilm,
		`SELECT `+filmColumns+` FROM movie_films
         JOIN unnest($1::bigint[]) WITH ORDINALITY AS want(id, n) ON want.id = tmdb_key
         ORDER BY want.n`, ids)
}

// deleteOldPosters removes poster bytes fetched before cutoff, and says how
// many.
func deleteOldPosters(ctx context.Context, q store.Querier, cutoff time.Time) (int, error) {
	return store.ExecCount(ctx, q, "delete old movie posters",
		`DELETE FROM movie_posters WHERE fetched_at < $1`, cutoff)
}

// oldFilmIDs are the films fetched before cutoff.
func oldFilmIDs(ctx context.Context, q store.Querier, cutoff time.Time) ([]int64, error) {
	return store.QueryAll(ctx, q, "list old movie films", store.Value[int64],
		`SELECT tmdb_key FROM movie_films WHERE fetched_at < $1 ORDER BY tmdb_key`, cutoff)
}

// deleteFilm removes one film and, by cascade, its poster. store.ErrReferenced
// when a later table points at it, which is how that table keeps it.
func deleteFilm(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, "delete movie film", `DELETE FROM movie_films WHERE tmdb_key = $1`, id)
}

// Poster is the bytes kept for one film's poster.
type Poster struct {
	ID        int64
	Path      string
	Bytes     []byte
	FetchedAt time.Time
}

func scanPoster(row store.Row) (Poster, error) {
	var p Poster
	err := row.Scan(&p.ID, &p.Path, &p.Bytes, &p.FetchedAt)
	return p, err
}

// getPoster reads a film's kept poster. store.ErrNotFound when none is kept.
func getPoster(ctx context.Context, q store.Querier, id int64) (Poster, error) {
	return store.QueryOne(ctx, q, "get movie poster", scanPoster,
		`SELECT tmdb_key, poster_path, bytes, fetched_at FROM movie_posters WHERE tmdb_key = $1`, id)
}

// putPoster keeps a poster, replacing the one before it. The film must be
// kept. The content type is always image/jpeg: only a JPEG is accepted.
func putPoster(ctx context.Context, q store.Querier, p Poster) error {
	return store.Exec(ctx, q, "put movie poster", `
INSERT INTO movie_posters (tmdb_key, poster_path, content_type, bytes, fetched_at)
VALUES ($1, $2, 'image/jpeg', $3, $4)
ON CONFLICT (tmdb_key) DO UPDATE SET
    poster_path = EXCLUDED.poster_path, bytes = EXCLUDED.bytes, fetched_at = EXCLUDED.fetched_at`,
		p.ID, p.Path, p.Bytes, p.FetchedAt)
}

// shelfNew is the one shelf there is: films that are out or about to be.
const shelfNew = "new"

// swapShelf makes the shelf these films and removes the seeded films that
// are on no shelf, in one transaction: a reader sees the old shelf or the new
// one, never none, and a failure leaves the old one whole. It reports whether
// the list changed. No call outside the database belongs inside it.
func swapShelf(ctx context.Context, db *store.DB, shelf string, ids []int64, at time.Time) (changed bool, err error) {
	err = db.InTx(ctx, func(tx store.Tx) error {
		var err error
		if changed, err = replaceShelf(ctx, tx, shelf, ids, at); err != nil {
			return err
		}
		if _, err = deleteOffShelfSamples(ctx, tx); err != nil {
			return fmt.Errorf("movies: clear seeded films: %w", err)
		}
		return nil
	})
	return changed, err
}

// replaceShelf makes a shelf exactly these films, in this order, and says when
// it was read. The films must be kept. It reports whether the list changed.
// Run it in a transaction.
func replaceShelf(ctx context.Context, q store.Querier, shelf string, ids []int64, at time.Time) (bool, error) {
	before, err := store.QueryAll(ctx, q, "list movie shelf ids", store.Value[int64],
		`SELECT tmdb_key FROM movie_shelf_films WHERE shelf_key = $1 ORDER BY position`, shelf)
	if err != nil {
		return false, err
	}
	if err := store.Exec(ctx, q, "set movie shelf time", `
INSERT INTO movie_shelves (shelf_key, synced_at) VALUES ($1, $2)
ON CONFLICT (shelf_key) DO UPDATE SET synced_at = EXCLUDED.synced_at`, shelf, at); err != nil {
		return false, err
	}
	if _, err := store.ExecCount(ctx, q, "clear movie shelf", `DELETE FROM movie_shelf_films WHERE shelf_key = $1`, shelf); err != nil {
		return false, err
	}
	if err := store.Exec(ctx, q, "fill movie shelf", `
INSERT INTO movie_shelf_films (shelf_key, position, tmdb_key)
SELECT $1, n - 1, id FROM unnest($2::bigint[]) WITH ORDINALITY AS want(id, n)`, shelf, ids); err != nil {
		return false, err
	}
	return !slices.Equal(before, ids), nil
}

// shelfFilms reads a shelf's films in the order it was synced. at is nil when
// the shelf was never read.
func shelfFilms(ctx context.Context, q store.Querier, shelf string) (films []Film, at *time.Time, err error) {
	ids, err := store.QueryAll(ctx, q, "list movie shelf ids", store.Value[int64],
		`SELECT tmdb_key FROM movie_shelf_films WHERE shelf_key = $1 ORDER BY position`, shelf)
	if err != nil {
		return nil, nil, err
	}
	if films, err = getFilms(ctx, q, ids); err != nil {
		return nil, nil, err
	}
	t, err := store.QueryOne(ctx, q, "get movie shelf time", store.Value[time.Time],
		`SELECT synced_at FROM movie_shelves WHERE shelf_key = $1`, shelf)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return films, nil, nil
	case err != nil:
		return nil, nil, err
	}
	return films, &t, nil
}

// staleDetailIDs are the kept films among ids that have no detail read or
// one before cutoff, the never-read first, at most limit. The films in skip
// are left out, so they take no slot.
func staleDetailIDs(ctx context.Context, q store.Querier, ids []int64, cutoff time.Time, limit int, skip []int64) ([]int64, error) {
	skip = append([]int64{}, skip...)
	return store.QueryAll(ctx, q, "list movie films needing detail", store.Value[int64],
		`SELECT tmdb_key FROM movie_films
         JOIN unnest($1::bigint[]) WITH ORDINALITY AS want(id, n) ON want.id = tmdb_key
         WHERE (detail_fetched_at IS NULL OR detail_fetched_at < $2) AND NOT (tmdb_key = ANY($4::bigint[]))
         ORDER BY detail_fetched_at NULLS FIRST, want.n LIMIT $3`, ids, cutoff, limit, skip)
}

// deleteSampleFilms removes every film a seed wrote, when there is one, and
// the times the shelf and the sets were read, so the sync reads them all
// again. Their posters, places on a shelf or a set, asks and a Friday pick
// naming one go with them: that Friday is open again.
func deleteSampleFilms(ctx context.Context, db *store.DB) error {
	return db.InTx(ctx, func(tx store.Tx) error {
		n, err := store.ExecCount(ctx, tx, "delete sample movie films", `DELETE FROM movie_films WHERE is_sample`)
		if err != nil || n == 0 {
			return err
		}
		return store.Exec(ctx, tx, "delete movie shelf times", `DELETE FROM movie_shelves`)
	})
}

// deleteOffShelfSamples removes the films a seed wrote that are on no shelf,
// and says how many. Their posters go with them.
func deleteOffShelfSamples(ctx context.Context, q store.Querier) (int, error) {
	return store.ExecCount(ctx, q, "delete off-shelf sample movie films", `
DELETE FROM movie_films
WHERE is_sample
  AND NOT EXISTS (SELECT 1 FROM movie_shelf_films s WHERE s.tmdb_key = movie_films.tmdb_key)
  AND NOT EXISTS (SELECT 1 FROM movie_seerr_films m WHERE m.tmdb_key = movie_films.tmdb_key)`)
}

// shelfTime is when a shelf or a set was last read, nil when never.
func shelfTime(ctx context.Context, q store.Querier, shelf string) (*time.Time, error) {
	t, err := store.QueryOne(ctx, q, "get movie shelf time", store.Value[time.Time],
		`SELECT synced_at FROM movie_shelves WHERE shelf_key = $1`, shelf)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	}
	return &t, nil
}

// mirrorIDs are the films in one state of what Seerr last said, in order.
func mirrorIDs(ctx context.Context, q store.Querier, state string) ([]int64, error) {
	return store.QueryAll(ctx, q, "list mirrored movie films", store.Value[int64],
		`SELECT tmdb_key FROM movie_seerr_films WHERE state = $1 ORDER BY position`, state)
}

// unreadFilm is a film Seerr has not given in full: a library film with no
// row yet, or a kept one whose refresh failed. How many full reads of it
// failed, and when the last one did.
type unreadFilm struct {
	ID       int64
	Attempts int32
	TriedAt  *time.Time
	// Kept is whether the film has a row: it shows, but its details are old.
	Kept bool
}

// unreadFilms are the library films the last runs had not read in full, in
// order.
func unreadFilms(ctx context.Context, q store.Querier) ([]unreadFilm, error) {
	return store.QueryAll(ctx, q, "list unread movie films", func(row store.Row) (unreadFilm, error) {
		var u unreadFilm
		err := row.Scan(&u.ID, &u.Attempts, &u.TriedAt, &u.Kept)
		return u, err
	}, `SELECT u.tmdb_key, u.attempts, u.tried_at, EXISTS (SELECT 1 FROM movie_films f WHERE f.tmdb_key = u.tmdb_key)
        FROM movie_seerr_unread u ORDER BY u.position`)
}

// failedIDs are the films whose request Seerr last said failed.
func failedIDs(ctx context.Context, q store.Querier) ([]int64, error) {
	return store.QueryAll(ctx, q, "list failed movie requests", store.Value[int64],
		`SELECT tmdb_key FROM movie_seerr_films WHERE seerr_status = 'failed' ORDER BY tmdb_key`)
}

// mirrorShelf reads the films in one state, in order. at is nil when that was
// never read.
func mirrorShelf(ctx context.Context, q store.Querier, state string) (films []Film, at *time.Time, err error) {
	ids, err := mirrorIDs(ctx, q, state)
	if err != nil {
		return nil, nil, err
	}
	if films, err = getFilms(ctx, q, ids); err != nil {
		return nil, nil, err
	}
	if at, err = shelfTime(ctx, q, state); err != nil {
		return nil, nil, err
	}
	return films, at, nil
}

type mirrorRow struct {
	ID      int64
	State   string
	Status  string
	Name    *string
	AskedBy int64
}

// mirrorStates reads what Seerr last said of these films, and whether it
// was ever read.
func mirrorStates(ctx context.Context, q store.Querier, ids []int64) (rows map[int64]mirrorRow, read bool, err error) {
	list, err := store.QueryAll(ctx, q, "get mirrored movie states", func(row store.Row) (mirrorRow, error) {
		var m mirrorRow
		var by *int64
		err := row.Scan(&m.ID, &m.State, &m.Status, &m.Name, &by)
		if by != nil {
			m.AskedBy = *by
		}
		return m, err
	}, `
SELECT m.tmdb_key, m.state, m.seerr_status,
       CASE WHEN a.tmdb_key IS NULL THEN m.asked_by_name END,
       CASE WHEN a.tmdb_key IS NULL THEN sp.person_id ELSE ap.id END
FROM movie_seerr_films m LEFT JOIN movie_asks a ON a.tmdb_key = m.tmdb_key
LEFT JOIN people ap ON ap.id = a.person_id AND ap.active
LEFT JOIN (SELECT sp.seerr_user, sp.person_id FROM movie_seerr_people sp
           JOIN people p ON p.id = sp.person_id AND p.active) sp ON sp.seerr_user = m.asked_seerr_user
WHERE m.tmdb_key = ANY($1::bigint[])`, ids)
	if err != nil {
		return nil, false, err
	}
	rows = make(map[int64]mirrorRow, len(list))
	for _, m := range list {
		rows[m.ID] = m
	}
	at, err := shelfTime(ctx, q, stateComing)
	return rows, at != nil, err
}

// swapMirror makes the sets exactly these films in this order, and removes
// the seeded films that are on no shelf and in no set, in one transaction: a
// reader sees the old sets or the new ones, never none. The films must be
// kept. homeRead says the films at home were read now, not carried over. It
// reports whether anything changed. No call outside the database belongs
// inside it. answered are the films a parent answered after the read the
// films come from began: their rows are kept as they are now, not replaced
// by that older read.
func swapMirror(ctx context.Context, db *store.DB, films []mirrored, unread []unreadFilm, homeRead bool, at time.Time, began int64) (changed bool, err error) {
	err = db.InTx(ctx, func(tx store.Tx) error {
		// Take every mirrored row first. An answer in flight holds its film's
		// row until it commits (keepAnswer writes the row and its note in one
		// transaction), so this waits for it, and the notes read next include
		// it; an answer that starts after waits for the swap, finds its row
		// replaced, and writes again on the new one (keepAnswer). So an answer is
		// never lost to a swap, whichever of them is first.
		if err := store.Exec(ctx, tx, "lock mirrored movie films", `SELECT 1 FROM movie_seerr_films FOR UPDATE`); err != nil {
			return fmt.Errorf("movies: wait for answers in flight: %w", err)
		}
		var err error
		answered, err := answeredSince(ctx, tx, began)
		if err != nil {
			return err
		}
		if films, err = keepAnswered(ctx, tx, films, answered); err != nil {
			return err
		}
		if changed, err = replaceMirror(ctx, tx, films, unread, homeRead, at); err != nil {
			return err
		}
		if _, err = deleteOffShelfSamples(ctx, tx); err != nil {
			return fmt.Errorf("movies: clear seeded films: %w", err)
		}
		return nil
	})
	return changed, err
}

// answersSoFar is the number of the last answer made, 0 before any: what a
// Sync takes before it reads Seerr. Any answer numbered above it was made
// after the Sync began. It reads the sequence without taking a number.
func answersSoFar(ctx context.Context, q store.Querier) (int64, error) {
	n, err := store.QueryOne(ctx, q, "read the last movie answer number", store.Value[int64],
		`SELECT CASE WHEN is_called THEN last_value ELSE 0 END FROM movie_answers_seq`)
	if err != nil {
		return 0, fmt.Errorf("movies: read the answer counter: %w", err)
	}
	return n, nil
}

// answeredSince lists the films answered after the Sync's start number, and
// forgets old notes. A note is dropped only when it is numbered at or below
// the start of the swap before this one (movie_answer_swaps): that Sync read
// Seerr after the note was written, and this Sync is a second later one, so
// a Sync that began earlier would have to outlast two whole runs to still
// need it. Once one Sync per integration runs at a time on every copy (the
// sync lock), the second condition is needless but harmless.
func answeredSince(ctx context.Context, q store.Querier, began int64) ([]int64, error) {
	ids, err := store.QueryAll(ctx, q, "list movies answered since a Sync began", store.Value[int64],
		`SELECT tmdb_key FROM movie_answered WHERE number > $1`, began)
	if err != nil {
		return nil, fmt.Errorf("movies: read the answers made during a Sync: %w", err)
	}
	if err := store.Exec(ctx, q, "forget old movie answers", `
WITH before AS (
    SELECT began FROM movie_answer_swaps WHERE only_row
), gone AS (
    DELETE FROM movie_answered WHERE number <= coalesce((SELECT began FROM before), 0)
)
INSERT INTO movie_answer_swaps (only_row, began) VALUES (true, $1)
ON CONFLICT (only_row) DO UPDATE SET began = GREATEST(movie_answer_swaps.began, EXCLUDED.began)`, began); err != nil {
		return nil, fmt.Errorf("movies: forget old answers: %w", err)
	}
	return ids, nil
}

// keepAnswered puts the rows of films answered since the read in place of
// the read's: what the row says now, or no entry when the answer dropped it.
func keepAnswered(ctx context.Context, q store.Querier, films []mirrored, answered []int64) ([]mirrored, error) {
	if len(answered) == 0 {
		return films, nil
	}
	now, err := store.QueryAll(ctx, q, "read answered movie rows", func(row store.Row) (mirrored, error) {
		var m mirrored
		err := row.Scan(&m.ID, &m.State, &m.Seerr, &m.RequestID)
		return m, err
	}, `SELECT tmdb_key, state, seerr_status, coalesce(seerr_request, 0) FROM movie_seerr_films WHERE tmdb_key = ANY($1::bigint[])`, answered)
	if err != nil {
		return nil, fmt.Errorf("movies: read answered films: %w", err)
	}
	current := make(map[int64]mirrored, len(now))
	for _, m := range now {
		current[m.ID] = m
	}
	out := make([]mirrored, 0, len(films))
	for _, f := range films {
		if !slices.Contains(answered, f.ID) {
			out = append(out, f)
			continue
		}
		if c, ok := current[f.ID]; ok {
			f.State, f.Seerr, f.RequestID = c.State, c.Seerr, c.RequestID
			out = append(out, f)
		}
	}
	return out, nil
}

// replaceMirror is swapMirror's writes. Run it in a transaction.
func replaceMirror(ctx context.Context, q store.Querier, films []mirrored, unread []unreadFilm, homeRead bool, at time.Time) (bool, error) {
	read := func() ([]string, error) {
		return store.QueryAll(ctx, q, "list mirrored movie rows", store.Value[string],
			`SELECT tmdb_key::text || ':' || state || ':' || seerr_status || ':' || coalesce(asked_by_name, '') || ':' || coalesce(seerr_request, 0) || ':' || coalesce(asked_seerr_user, 0) FROM movie_seerr_films ORDER BY position`)
	}
	before, err := read()
	if err != nil {
		return false, err
	}
	n := len(films)
	ids, states, statuses, names, positions, requests, users := make([]int64, n), make([]string, n), make([]string, n), make([]string, n), make([]int32, n), make([]int64, n), make([]int64, n)
	for i, f := range films {
		ids[i], states[i], statuses[i], positions[i], requests[i], users[i] = f.ID, f.State, f.Seerr, int32(i), f.RequestID, f.SeerrUser
		if f.Name != nil {
			names[i] = *f.Name
		}
	}
	if _, err := store.ExecCount(ctx, q, "clear mirrored movie films", `DELETE FROM movie_seerr_films`); err != nil {
		return false, err
	}
	if err := store.Exec(ctx, q, "fill mirrored movie films", `
INSERT INTO movie_seerr_films (tmdb_key, state, seerr_status, asked_by_name, position, seerr_request, asked_seerr_user)
SELECT id, state, status, NULLIF(name, ''), position, NULLIF(request, 0), NULLIF(seerr_user, 0)
FROM unnest($1::bigint[], $2::text[], $3::text[], $4::text[], $5::int[], $6::bigint[], $7::bigint[]) AS want(id, state, status, name, position, request, seerr_user)`,
		ids, states, statuses, names, positions, requests, users); err != nil {
		return false, err
	}
	if _, err := store.ExecCount(ctx, q, "clear unread movie films", `DELETE FROM movie_seerr_unread`); err != nil {
		return false, err
	}
	if len(unread) > 0 {
		uids, positions, attempts := make([]int64, len(unread)), make([]int32, len(unread)), make([]int32, len(unread))
		tried := make([]*time.Time, len(unread))
		for i, u := range unread {
			uids[i], positions[i], attempts[i], tried[i] = u.ID, int32(i), u.Attempts, u.TriedAt
		}
		if err := store.Exec(ctx, q, "fill unread movie films", `
INSERT INTO movie_seerr_unread (tmdb_key, position, attempts, tried_at)
SELECT id, position, attempts, tried_at FROM unnest($1::bigint[], $2::int[], $3::int[], $4::timestamptz[]) AS want(id, position, attempts, tried_at)`,
			uids, positions, attempts, tried); err != nil {
			return false, err
		}
	}
	shelves := []string{stateWaiting, stateComing}
	if homeRead {
		shelves = append(shelves, stateHome)
	}
	for _, shelf := range shelves {
		if err := store.Exec(ctx, q, "set movie set time", `
INSERT INTO movie_shelves (shelf_key, synced_at) VALUES ($1, $2)
ON CONFLICT (shelf_key) DO UPDATE SET synced_at = EXCLUDED.synced_at`, shelf, at); err != nil {
			return false, err
		}
	}
	after, err := read()
	if err != nil {
		return false, err
	}
	return !slices.Equal(before, after), nil
}

// seededOn says a shelf (new) or the mirror's sets (any other key) hold a
// film a seed wrote, which a real read replaces whatever its age.
func seededOn(ctx context.Context, q store.Querier, shelf string) (bool, error) {
	if shelf == shelfNew {
		return store.QueryOne(ctx, q, "check seeded shelf", store.Value[bool], `
SELECT EXISTS (SELECT 1 FROM movie_shelf_films s JOIN movie_films f ON f.tmdb_key = s.tmdb_key
               WHERE s.shelf_key = 'new' AND f.is_sample)`)
	}
	return store.QueryOne(ctx, q, "check seeded sets", store.Value[bool], `
SELECT EXISTS (SELECT 1 FROM movie_seerr_films m JOIN movie_films f ON f.tmdb_key = m.tmdb_key WHERE f.is_sample)`)
}

// seerrMapping is which person each mapped Seerr user is.
func seerrMapping(ctx context.Context, q store.Querier) (map[int64]int64, error) {
	type pair struct{ user, person int64 }
	rows, err := store.QueryAll(ctx, q, "list seerr user mapping", func(row store.Row) (pair, error) {
		var p pair
		return p, row.Scan(&p.user, &p.person)
	}, `SELECT seerr_user, person_id FROM movie_seerr_people`)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]int64, len(rows))
	for _, p := range rows {
		out[p.user] = p.person
	}
	return out, nil
}

// mapSeerrPerson says the Seerr user is the person. store.ErrReferenced when
// the person is gone.
func mapSeerrPerson(ctx context.Context, q store.Querier, user, person int64) error {
	return store.Exec(ctx, q, "map seerr user", `
INSERT INTO movie_seerr_people (seerr_user, person_id) VALUES ($1, $2)
ON CONFLICT (seerr_user) DO UPDATE SET person_id = EXCLUDED.person_id`, user, person)
}

// clearSeerrPerson takes the mapping of a Seerr user away; none is fine.
func clearSeerrPerson(ctx context.Context, q store.Querier, user int64) error {
	return store.Exec(ctx, q, "clear seerr user mapping", `DELETE FROM movie_seerr_people WHERE seerr_user = $1`, user)
}

// postersDue are the films the Movies screens open with, waiting and coming
// first, then New releases, then the library, that have a poster path and no
// kept poster of that path fetched at or after cutoff.
func postersDue(ctx context.Context, q store.Querier, cutoff time.Time) ([]int64, error) {
	return store.QueryAll(ctx, q, "list movie posters due", store.Value[int64], `
SELECT f.tmdb_key FROM movie_films f
JOIN (
  SELECT tmdb_key, CASE WHEN state = $2 THEN 2 ELSE 0 END AS rank, position FROM movie_seerr_films
  UNION ALL
  SELECT tmdb_key, 1 AS rank, position FROM movie_shelf_films
) shown ON shown.tmdb_key = f.tmdb_key
LEFT JOIN movie_posters p ON p.tmdb_key = f.tmdb_key AND p.poster_path = f.poster_path AND p.fetched_at >= $1
WHERE f.poster_path IS NOT NULL AND p.tmdb_key IS NULL
GROUP BY f.tmdb_key
ORDER BY min(shown.rank), min(shown.position), f.tmdb_key`, cutoff, stateHome)
}
