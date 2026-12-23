package movies

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// keepFor is how long a film or a poster is kept after it was last fetched:
// six months, the most the data's terms allow. Nothing here may be raised
// without reading them again.
const keepFor = 150 * 24 * time.Hour

// Jobs is what the module does without being asked: clear what is too old.
func (s *Service) Jobs() []worker.Job {
	return []worker.Job{{Name: ID + ".purge", Every: 24 * time.Hour, Run: s.Purge}}
}

// Purge deletes poster bytes and film rows fetched more than 150 days ago. It
// goes one film at a time so that a film a later table still needs survives:
// such a table points at movie_films with ON DELETE RESTRICT, the delete is
// refused with store.ErrReferenced, and the film (and its poster row) stay.
// A film held by a later table is kept past 150 days by the foreign key, so
// every job that holds films must refresh the film from Seerr on its Sync (so
// fetched_at stays under the cap); that is tracked on issue #476.
// A poster's bytes are cleared whatever its film is: they are fetched again
// when wanted. It says what it did only when it deleted something.
func (s *Service) Purge(ctx context.Context) error {
	started := s.deps.Clock.Now()
	cutoff := started.Add(-keepFor)

	posters, err := deleteOldPosters(ctx, s.deps.DB, cutoff)
	if err != nil {
		return fmt.Errorf("movies: purge: %w", err)
	}
	ids, err := oldFilmIDs(ctx, s.deps.DB, cutoff)
	if err != nil {
		return fmt.Errorf("movies: purge: %w", err)
	}
	films := 0
	for _, id := range ids {
		switch err := deleteFilm(ctx, s.deps.DB, id); {
		case err == nil:
			films++
		case errors.Is(err, store.ErrReferenced), errors.Is(err, store.ErrNotFound):
			// Kept on purpose, or already gone.
		default:
			return fmt.Errorf("movies: purge: %w", err)
		}
	}
	if films == 0 && posters == 0 {
		return nil
	}
	return kit.Record(ctx, s.deps, kit.Entry{
		Module: ID, Kind: "purge", Started: started,
		Title:  "Cleared old film details",
		Detail: "Removed what was kept for more than 150 days.",
		Facts:  []kit.Fact{kit.Count("Films", films), kit.Count("Posters", posters)},
	})
}
