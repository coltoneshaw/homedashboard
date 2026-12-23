// Package meals is the week's meal plan, the prep that has to happen ahead,
// and the recipes.
//
// The recipes are built: a recipe with its ingredients, steps and prep steps,
// read by any enrolled screen and written by a parent. Nothing in meals is
// private to a person, so nothing here is a visibility thing: the recipes,
// and later the plan, the list and the stock, belong to the family. The plan
// and the to-do source are still the Foundation stub and answer with nothing.
package meals

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// ID is the module's id, and the topic its screens read again.
const ID = "meals"

// Service is the meals feature. It is a to-do source ("mealPrep") and the
// home.DinnerSource.
type Service struct {
	deps home.Deps

	mu sync.Mutex
	// loading are the picture reads in flight, by picture, so that two
	// first asks for one picture call Mealie once.
	loading map[imageAsk]chan struct{}
	// failed is when a picture last failed to be fetched. Memory only: a
	// restart forgets it, which at worst asks again.
	failed map[imageAsk]time.Time
}

// New builds the service.
func New(deps home.Deps) *Service {
	return &Service{deps: deps, loading: map[imageAsk]chan struct{}{}, failed: map[imageAsk]time.Time{}}
}

// Key names the to-do source.
func (s *Service) Key() string { return "mealPrep" }

// Todos lists the prep steps due on a date.
func (s *Service) Todos(context.Context, home.TodoQuery) ([]home.Todo, error) { return nil, nil }

// SetDone ticks or un-ticks a prep step.
func (s *Service) SetDone(_ context.Context, id string, _ dates.Date, _ bool, _ auth.Principal, _ int64) (home.TodoChange, error) {
	return home.TodoChange{}, fmt.Errorf("meals: todo %q: %w", id, store.ErrNotFound)
}

// GetAhead returns the prep step worth doing today, or nil. Nothing is built
// to say it yet (the ahead steps come with the to-dos).
func (s *Service) GetAhead(context.Context, dates.Date) (*home.GetAhead, error) {
	return nil, nil
}

// DayTopics are what an open screen reads again when the day changes
// (home.DayBound).
func (s *Service) DayTopics() []string { return []string{"meals"} }
