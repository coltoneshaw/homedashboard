package goals

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

// moduleUpdated is the platform's event when a parent switches a module on
// or off (internal/httpapi/routes_modules.go). It is the platform's name,
// not a module's id.
const moduleUpdated = "module.updated"

// personUpdated is the platform's event when a person is changed, made
// inactive or active again among them (internal/httpapi/routes_people.go).
const personUpdated = "person.updated"

// dirtySet is the modules whose readings may have changed since the job
// last read them, and when it last read every module.
type dirtySet struct {
	mu       sync.Mutex
	modules  map[string]bool
	all      bool
	people   bool // a person changed: the job looks for one made inactive
	lastFull time.Time
}

// mark notes that a module's readings may have changed.
func (d *dirtySet) mark(module string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.modules == nil {
		d.modules = map[string]bool{}
	}
	d.modules[module] = true
}

// markAll notes that every module's readings may have changed.
func (d *dirtySet) markAll() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.all = true
}

// markPeople notes that a person changed.
func (d *dirtySet) markPeople() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.people = true
}

// takePeople answers whether a person changed since it was last asked, and
// forgets it.
func (d *dirtySet) takePeople() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	people := d.people
	d.people = false
	return people
}

// take empties the set and answers what was in it: every module when all is
// true, or when an hour has passed since the last full pass at now.
func (d *dirtySet) take(now time.Time) (modules []string, all bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	all = d.all || now.Sub(d.lastFull) >= time.Hour
	for m := range d.modules {
		modules = append(modules, m)
	}
	slices.Sort(modules)
	d.modules, d.all = nil, false
	if all {
		d.lastFull = now
	}
	return modules, all
}

// Handle hears every event before the screens do. It does no I/O, as a sink
// runs inside Publish: an event on the topic of a module that offers goals
// marks that module for the job, a module switched on or off marks every
// one, and a person changed marks the people. Goals' own events mark
// nothing: Goals offers nothing.
func (s *Service) Handle(_ context.Context, e events.Event) error {
	switch e.Type {
	case moduleUpdated:
		s.dirty.markAll()
		return nil
	case personUpdated:
		s.dirty.markPeople()
		return nil
	}
	for _, topic := range e.Topics {
		if s.offers(topic) {
			s.dirty.mark(topic)
		}
	}
	return nil
}

// offers reports whether a module has at least one offer in code. A module's
// topic is its id, so this is also whether a topic is an offering module's.
func (s *Service) offers(module string) bool {
	return module != moduleID && slices.ContainsFunc(s.offersInCode(), func(o home.GoalOffer) bool { return o.Module == module })
}
