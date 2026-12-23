package movies

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/seed"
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

// Seed writes the sample shelf for make seed: the films, a drawn poster each
// (kept as the poster route keeps one fetched from Seerr, so it answers with
// nothing behind it) and the shelf in order, as the sync would write them. A
// shelf a real sync has written is left alone.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	have, _, err := shelfFilms(ctx, env.DB, shelfNew)
	if err != nil {
		return fmt.Errorf("movies: seed: %w", err)
	}
	for i := range have {
		if !have[i].IsSample {
			return nil
		}
	}
	now := env.Clock.Now()
	ids := make([]int64, 0, len(sampleFilms))
	for _, sf := range sampleFilms {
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
			return fmt.Errorf("movies: seed: %w", err)
		}
		b, err := DrawPoster(sf.id, sf.title)
		if err != nil {
			return fmt.Errorf("movies: seed: %w", err)
		}
		if err := putPoster(ctx, env.DB, Poster{ID: sf.id, Path: path, Bytes: b, FetchedAt: now}); err != nil {
			return fmt.Errorf("movies: seed: %w", err)
		}
		ids = append(ids, sf.id)
	}
	if _, err := replaceShelf(ctx, env.DB, shelfNew, ids, now); err != nil {
		return fmt.Errorf("movies: seed: %w", err)
	}
	return nil
}
