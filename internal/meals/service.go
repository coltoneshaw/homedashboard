// Package meals is the week's meal plan, the prep that has to happen ahead,
// and the recipes.
//
// The recipes are built: a recipe with its ingredients, steps and prep steps,
// read by any enrolled screen and written by a parent. Nothing in meals is
// private to a person, so nothing here is a visibility thing: the recipes,
// and later the plan, the list and the stock, belong to the family. The get-ahead
// steps of a planned dinner are to-dos (prep.go).
package meals

import (
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/home"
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

// DayTopics are what an open screen reads again when the day changes
// (home.DayBound).
func (s *Service) DayTopics() []string { return []string{"meals"} }
