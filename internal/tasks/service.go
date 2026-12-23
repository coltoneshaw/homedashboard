// Package tasks is the one-off things a parent assigns to someone.
//
// This is Foundation's stub. It answers every question with nothing, so the
// shared screens build and run before the feature lands; the tasks package
// replaces the contents of this file.
package tasks

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Service is the tasks feature. It is a to-do source ("task").
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Key names the to-do source.
func (s *Service) Key() string { return "task" }

// Todos lists the tasks for a date.
func (s *Service) Todos(context.Context, home.TodoQuery) ([]home.Todo, error) { return nil, nil }

// SetDone marks a task done or reopens it.
func (s *Service) SetDone(_ context.Context, id string, _ dates.Date, _ bool, _ auth.Principal, _ int64) (home.TodoChange, error) {
	return home.TodoChange{}, fmt.Errorf("tasks: todo %q: %w", id, store.ErrNotFound)
}

// DayTopics are what an open screen reads again when the day changes
// (home.DayBound).
func (s *Service) DayTopics() []string { return []string{"todos"} }
