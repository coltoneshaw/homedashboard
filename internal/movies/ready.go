package movies

import (
	"context"
	"fmt"
	"strconv"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// noticeReady is raised when a film somebody asked for is now at home: for
// the person who asked and the parents, or the parents alone when it was
// asked for here and no person is known. Its subject is the film.
const noticeReady = ID + ".ready"

// tellReady raises a ready notice for each film in sets that is at home now
// and was waiting or on its way at the last Sync. Only that change tells
// anyone, so a film already at home when first read is never news. Seeded
// films are gone before this runs (pullFilms deletes them). A film nobody asked for here and no family member asked for in
// Seerr tells nobody. It is never cleared, so a film is told of once: raising
// it again changes the notice that is up, or nothing once it is dismissed.
func (s *Service) tellReady(ctx context.Context, sets []mirrored) error {
	var atHome []int64
	for _, m := range sets {
		if m.State == stateHome {
			atHome = append(atHome, m.ID)
		}
	}
	before, _, err := mirrorStates(ctx, s.deps.DB, atHome)
	if err != nil {
		return fmt.Errorf("movies: read what the films at home were: %w", err)
	}
	for _, m := range sets {
		was, ok := before[m.ID]
		if !ok || (was.State != stateWaiting && was.State != stateComing) {
			continue
		}
		var to kit.RaiseOption
		switch {
		case was.AskedBy != 0:
			to = kit.For(was.AskedBy)
		case was.AskedHere:
			to = kit.ForParents()
		default:
			continue
		}
		_, err := kit.Raise(ctx, s.deps, store.NoticeParams{
			Type: noticeReady, Subject: strconv.FormatInt(m.ID, 10), Kind: "event",
			Title: m.Title + " is ready to watch",
		}, to)
		if err != nil {
			return fmt.Errorf("movies: raise a ready film: %w", err)
		}
	}
	return nil
}
