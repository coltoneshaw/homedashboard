package movies

import (
	"context"
	"fmt"
	"strconv"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// noticeReady is raised when a film somebody asked for is now at home: for
// the person who asked and the parents, or the parents alone when no person
// is known or the asker may not see a film of its age. Its subject is the film.
const noticeReady = ID + ".ready"

// readyPushLine is all a phone is told of a film that is ready: never which.
const readyPushLine = "A film is ready"

// PushLines is what a phone is told of the movies' notices.
func (s *Service) PushLines() []home.PushLine {
	return []home.PushLine{{Type: noticeReady, Line: readyPushLine}}
}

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
	kept, err := getFilms(ctx, s.deps.DB, atHome)
	if err != nil {
		return fmt.Errorf("movies: read the ages of the films at home: %w", err)
	}
	ages := make(map[int64]Age, len(kept))
	for i := range kept {
		ages[kept[i].ID] = kept[i].Age
	}
	for _, m := range sets {
		was, ok := before[m.ID]
		if !ok || (was.State != stateWaiting && was.State != stateComing) {
			continue
		}
		if was.AskedBy == 0 && !was.AskedHere {
			continue
		}
		to := kit.ForParents()
		if was.AskedBy != 0 {
			// A film with no details kept has no age, which is Grown-ups.
			sees, err := s.personMay(ctx, was.AskedBy, ages[m.ID])
			if err != nil {
				return err
			}
			if sees {
				to = kit.For(was.AskedBy)
			}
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

// personMay says whether this person may see a film of this age.
func (s *Service) personMay(ctx context.Context, id int64, age Age) (bool, error) {
	person, err := kit.ActivePerson(ctx, s.deps.DB, id)
	if err != nil {
		return false, fmt.Errorf("movies: read who asked: %w", err)
	}
	sight, err := kit.SeesAs(ctx, s.deps.DB, auth.Principal{Kind: auth.KindPIN, Role: person.Role, PersonID: person.ID})
	if err != nil {
		return false, fmt.Errorf("movies: read what they see: %w", err)
	}
	return may(sight, age), nil
}
