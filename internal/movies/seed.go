package movies

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// sampleFilm is a film a seeded build holds, so New releases shows posters
// with no Seerr behind it. The titles are real, the dates are counted from
// today and the ids are the stand-in Seerr's (internal/mock/seerr), so a sync
// against it finds the same films. The first real sync replaces the shelf and
// removes these.
type sampleFilm struct {
	id      int64
	title   string
	days    int
	runtime int
	cert    string
	about   string
}

var sampleFilms = []sampleFilm{
	{1201, "Moana 2", -3, 100, "PG", "A voyager answers a call from the far seas and sails with a crew of strangers."},
	{1202, "Inside Out 2", -14, 96, "PG", "A girl turns thirteen and new feelings arrive without knocking."},
	{1203, "The Wild Robot", -25, 102, "PG", "A robot washed up on an island learns to look after a gosling."},
	{1204, "Wicked", -38, 160, "PG", "Two young witches meet at school and take very different roads."},
	{1205, "Zootopia 2", 7, 108, "PG", "A rabbit and a fox track a case through every district of the city."},
	{1206, "Dune: Part Two", 21, 166, "PG-13", "A young leader joins the desert people and a war begins."},
	{1207, "A Minecraft Movie", 35, 101, "PG", "Four misfits are pulled into a blocky world and have to build their way out."},
}

// sampleRequest is a film Seerr's requests have a say about: at home, on its
// way, waiting for a yes or declined. The ids are the stand-in Seerr's, so a
// sync against it finds the same films.
type sampleRequest struct {
	sampleFilm
	state, status, by string
	// user is the stand-in Seerr's id for who filed it (internal/mock/seerr),
	// 0 for none; by is that user's name there.
	user int64
}

// The stand-in Seerr's two requesting users. The seed maps neither to a
// person: a parent does that in Admin, as a household would.
const (
	seerrTern  = 2
	seerrHeron = 3
)

var sampleRequests = []sampleRequest{
	{sampleFilm{1003, "Finding Nemo", -8400, 100, "G", "A worried clownfish crosses the ocean to find his lost son."}, stateHome, seerrAvailable, "", 0},
	{sampleFilm{1002, "The Lion King", -11800, 88, "G", "A lion cub must grow up and take his place as king."}, stateHome, seerrAvailable, "", 0},
	{sampleFilm{1001, "Toy Story", -10950, 81, "G", "Toys that live when nobody is looking learn to share a bedroom."}, stateHome, seerrAvailable, "", 0},
	{sampleFilm{1010, "Paddington 2", -3300, 103, "PG", "A polite bear takes odd jobs to buy a gift and is blamed for a theft."}, stateComing, seerrApproved, "heron", seerrHeron},
	{sampleFilm{1008, "Matilda", -10300, 98, "PG", "A small girl who loves books finds she can move things with her mind."}, stateWaiting, seerrPending, "tern", seerrTern},
	{sampleFilm{1006, "E.T. the Extra-Terrestrial", -16000, 115, "PG", "A boy hides a visitor from space in his closet and helps him get home."}, stateDeclined, seerrDeclined, "tern", seerrTern},
}

// keepSample writes one seeded film and its drawn poster, kept as the poster
// route keeps one fetched from Seerr, so it answers with nothing behind it.
func keepSample(ctx context.Context, env *seed.Env, sf sampleFilm) error {
	now := env.Clock.Now()
	cert := sf.cert
	path := "/mockposter" + fmt.Sprint(sf.id) + ".jpg"
	runtime := sf.runtime
	about := sf.about
	day := env.Today.AddDays(sf.days)
	date := time.Date(day.Year, day.Month, day.Day, 0, 0, 0, 0, time.UTC)
	f := Film{
		ID: sf.id, Title: sf.title, ReleaseDate: &date, RuntimeMin: &runtime, Certification: &cert,
		Age: ageFor(cert), Overview: &about, PosterPath: &path, FetchedAt: now, DetailFetchedAt: &now, IsSample: true,
	}
	if err := upsertFilm(ctx, env.DB, f); err != nil {
		return err
	}
	b, err := DrawPoster(sf.id, sf.title)
	if err != nil {
		return err
	}
	return putPoster(ctx, env.DB, Poster{ID: sf.id, Path: path, Bytes: b, FetchedAt: now})
}

// Seed writes the sample shelf and the sample requests for make seed: the
// films, a drawn poster each and the sets in order, as the sync would write
// them. With Seerr connected it writes nothing, and the first real sync
// clears what an earlier seed wrote (deleteSampleFilms).
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	states, err := kit.IntegrationStates(ctx, s.deps)
	if err != nil {
		return fmt.Errorf("movies: seed: %w", err)
	}
	if states[SeerrKey] == kit.IntegrationConnected {
		return nil
	}
	if err := s.seedShelf(ctx, env); err != nil {
		return fmt.Errorf("movies: seed: %w", err)
	}
	if err := s.seedMirror(ctx, env); err != nil {
		return fmt.Errorf("movies: seed: %w", err)
	}
	if err := s.seedFriday(ctx, env); err != nil {
		return fmt.Errorf("movies: seed: %w", err)
	}
	if err := seedAsks(ctx, env); err != nil {
		return fmt.Errorf("movies: seed: %w", err)
	}
	return nil
}

// seedAsks says Matilda was asked for at the wall yesterday, with nobody
// signed in, and waits, and that a parent here answered E.T., as the wall
// keeps them.
func seedAsks(ctx context.Context, env *seed.Env) error {
	at := env.At(env.Day(-1), 18, 0)
	if err := keepAsk(ctx, env.DB, 1008, 0, 1008, stateWaiting, seerrPending, at); err != nil {
		return err
	}
	return store.Exec(ctx, env.DB, "seed a movie answer",
		`INSERT INTO movie_answered (tmdb_key, number) VALUES ($1, nextval('movie_answers_seq'))
		 ON CONFLICT (tmdb_key) DO UPDATE SET number = EXCLUDED.number`, int64(1006))
}

// seedFriday picks Toy Story, which the seeded library holds, for the coming
// Friday, as the first person, unless that Friday has a pick.
func (s *Service) seedFriday(ctx context.Context, env *seed.Env) error {
	on := env.Today.AddDays((5 - env.Today.Weekday() + 7) % 7)
	if _, err := getPick(ctx, env.DB, on); err == nil {
		return nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	who, err := store.QueryOne(ctx, env.DB, "first active person", store.Value[int64],
		`SELECT id FROM people WHERE active ORDER BY id LIMIT 1`)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return keepPick(ctx, env.DB, pick{On: on, Film: 1001, By: &who, PickedAt: env.Clock.Now()}, env.Today)
}

// seedMirror writes the films at home, on their way, waiting and declined,
// unless a real sync has.
func (s *Service) seedMirror(ctx context.Context, env *seed.Env) error {
	at, err := shelfTime(ctx, env.DB, stateComing)
	if err != nil {
		return err
	}
	if at != nil {
		return nil
	}
	sets := make([]mirrored, 0, len(sampleRequests))
	for i := range sampleRequests {
		r := &sampleRequests[i]
		if err := keepSample(ctx, env, r.sampleFilm); err != nil {
			return err
		}
		m := mirrored{ID: r.id, State: r.state, Seerr: r.status, SeerrUser: r.user}
		if r.by != "" {
			name := r.by
			m.Name = &name
		}
		sets = append(sets, m)
	}
	_, err = replaceMirror(ctx, env.DB, sets, nil, true, env.Clock.Now())
	return err
}

// seedShelf writes the New releases shelf unless a real sync has.
func (s *Service) seedShelf(ctx context.Context, env *seed.Env) error {
	have, _, err := shelfFilms(ctx, env.DB, shelfNew)
	if err != nil {
		return err
	}
	for i := range have {
		if !have[i].IsSample {
			return nil
		}
	}
	now := env.Clock.Now()
	ids := make([]int64, 0, len(sampleFilms))
	for _, sf := range sampleFilms {
		if err := keepSample(ctx, env, sf); err != nil {
			return err
		}
		ids = append(ids, sf.id)
	}
	_, err = replaceShelf(ctx, env.DB, shelfNew, ids, now)
	return err
}
