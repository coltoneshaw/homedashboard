package movies

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// The things a parent can show or hide. A catalog has no list to name each
// film in, so a film is for whoever may see its age: the two ages that need a
// rule are things, under Films. Everyone's films answer to Films itself, so
// closing it hides every film.
const (
	filmsThing    = ID + ".films"
	sevenUpThing  = filmsThing + ".sevenup"
	grownUpsThing = filmsThing + ".grownups"
)

// Things lists what a parent can show or hide (home.Visibles). Grown-ups
// starts closed: a parent opens it to the people they choose.
func (s *Service) Things(context.Context) ([]home.Thing, error) {
	return []home.Thing{
		{ID: filmsThing, Name: "Films", Open: true},
		{ID: sevenUpThing, Name: "Films, 7 and up", Parent: filmsThing, Open: true},
		{ID: grownUpsThing, Name: "Films, Grown-ups", Parent: filmsThing, Open: false},
	}, nil
}

var _ home.Visibles = (*Service)(nil)

// may says whether a reader's sight lets them see a film of this age. An age
// nobody knows is Grown-ups.
func may(sight kit.Sight, age Age) bool {
	switch age {
	case AgeEveryone:
		return sight.Can(true, filmsThing)
	case AgeSevenUp:
		return sight.Can(true, sevenUpThing, filmsThing)
	default:
		return sight.Can(false, grownUpsThing, filmsThing)
	}
}

// May says whether the reader of ctx may see a film of this age. A film
// asked for by id that they may not see is a 404.
func (s *Service) May(ctx context.Context, age Age) (bool, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return false, err
	}
	return may(sight, age), nil
}

// Visible keeps the items the reader of ctx may see, and says whether any
// were kept back from them (a parent is never kept anything). The same
// answer is a bare wall's and a visitor's.
func Visible[T any](ctx context.Context, s *Service, items []T, age func(T) Age) (visible []T, kept bool, err error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, false, err
	}
	visible = make([]T, 0, len(items))
	for _, it := range items {
		if may(sight, age(it)) {
			visible = append(visible, it)
		}
	}
	return visible, sight.Kept(), nil
}
