// Package fitness is each parent's training: the plan they keep for a week,
// the runs and lifts they did, and whether they are on pace this week.
//
// Who sees it: a person's training is theirs and the parents'. Each active
// parent is a thing a parent can show to others (fitness.person.<id>,
// closed until a parent opens it), and every read asks kit.Sees, so a child,
// the wall with nobody signed in and a token are sent nothing of a person
// they may not see: not in a list, a goal, the person's log or an event.
// Only parents keep a plan here, and only a parent logs a workout
// (kit.ActFor lets either parent keep either's): a kid has no account.
//
// Distances are hundredths of a mile and weights tenths of the household's
// weight unit (lb or kg, the Weight unit setting), whole numbers, and a pace
// is seconds per mile. Every number in the module is the household's own.
package fitness

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// ID is the module's key and its topic.
const ID = "fitness"

// peopleThing is the group every person's training is in: a rule on it
// covers everyone who has none of their own.
const peopleThing = ID + ".people"

// personThing is the id a person's rule is kept under. It starts with the
// module's id and does not change while the person is the same person.
func personThing(personID int64) string { return fmt.Sprintf("%s.person.%d", ID, personID) }

// Service is the fitness module.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Things are what a parent can show to some of the family: each active
// parent's training, closed to everyone else until a parent says otherwise.
func (s *Service) Things(ctx context.Context) ([]home.Thing, error) {
	parents, err := s.parents(ctx)
	if err != nil {
		return nil, err
	}
	things := make([]home.Thing, 0, 1+len(parents))
	things = append(things, home.Thing{ID: peopleThing, Name: "Workouts", Open: false})
	for i := range parents {
		p := &parents[i]
		things = append(things, home.Thing{ID: personThing(p.ID), Name: p.Name + "'s workouts", Parent: peopleThing, Open: false})
	}
	return things, nil
}

// parents are the people whose training is kept: the active parents, in the
// order a parent gave them.
func (s *Service) parents(ctx context.Context) ([]store.Person, error) {
	people, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("fitness: people: %w", err)
	}
	out := people[:0]
	for i := range people {
		if people[i].Role == auth.RoleParent {
			out = append(out, people[i])
		}
	}
	return out, nil
}

// visible are the parents whose training the reader may see, and the
// sight that said so (its Kept is read after the last question).
func (s *Service) visible(ctx context.Context) ([]store.Person, kit.Sight, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Sight{}, err
	}
	parents, err := s.parents(ctx)
	if err != nil {
		return nil, kit.Sight{}, err
	}
	out := parents[:0]
	for i := range parents {
		if sight.Can(false, personThing(parents[i].ID), peopleThing) {
			out = append(out, parents[i])
		}
	}
	return out, sight, nil
}

// canSee is whether a person is among those the reader may see. A person
// who is not a parent here, or may not be seen, is "not there": callers
// answer store.ErrNotFound for one asked for by id.
func canSee(people []store.Person, personID int64) bool {
	return slices.ContainsFunc(people, func(p store.Person) bool { return p.ID == personID })
}

// peopleIDs are the ids of the people a reader may see: what a query is
// bounded to, so it never reads anyone else's rows.
func peopleIDs(people []store.Person) []int64 {
	ids := make([]int64, 0, len(people))
	for i := range people {
		ids = append(ids, people[i].ID)
	}
	return ids
}

// plainText is a name or title as one line a person reads: control and
// format characters (newline, tab, bidi overrides, zero width) and NUL are
// dropped, then it is trimmed. The caller then checks its length.
func plainText(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(s)
}

var _ home.TileSeer = (*Service)(nil)

// NamingWidgets is the training tiles: each names the person it is for.
func (s *Service) NamingWidgets() []string {
	return []string{"fitness.done", "fitness.week", "fitness.log", "fitness.lifts", "fitness.next", "fitness.lift"}
}

// HiddenTiles hides a training tile for a person the reader may not see, or
// who is not a parent here any more, with one read of the family
// (home.TileSeer). A tile that names nobody yet is not hidden.
func (s *Service) HiddenTiles(ctx context.Context, tiles []home.Tile) ([]bool, error) {
	return home.HiddenByID(ctx, tiles, "personId", func(ctx context.Context, _ []int64) ([]int64, error) {
		people, _, err := s.visible(ctx)
		if err != nil {
			return nil, fmt.Errorf("fitness: hidden tiles: %w", err)
		}
		ids := make([]int64, len(people))
		for i := range people {
			ids[i] = people[i].ID
		}
		return ids, nil
	})
}
