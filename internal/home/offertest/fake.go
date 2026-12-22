package offertest

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"sync"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// Fake is a service that offers one thing and answers whatever a test put in
// it. It implements home.GoalOfferer.
type Fake struct {
	mu       sync.Mutex
	offer    home.GoalOffer
	readings []home.GoalReading
	since    dates.Date
	state    home.GoalSourceState
	failNext error
	suggest  *quantity.Quantity
	choices  map[string][]home.GoalChoice
	reads    int
}

var _ home.GoalOfferer = (*Fake)(nil)

// NewFake makes a fake that offers offer. It fills offer's Read, Since,
// Check, Suggest and Open from what a test sets on the fake, and its fields'
// Choices from Choices. The offer's own functions are replaced. The answer's
// state is ok until State says otherwise.
func NewFake(offer home.GoalOffer) *Fake {
	f := &Fake{offer: offer, state: home.GoalSourceState{State: home.GoalSourceOK}, choices: map[string][]home.GoalChoice{}}
	f.offer.Fields = slices.Clone(offer.Fields)
	for i := range f.offer.Fields {
		key := f.offer.Fields[i].Key
		f.offer.Fields[i].Choices = func(context.Context) ([]home.GoalChoice, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			return slices.Clone(f.choices[key]), nil
		}
	}
	f.offer.Read = f.read
	f.offer.Since = f.sinceDay
	f.offer.Check = f.check
	f.offer.Suggest = f.suggested
	f.offer.Open = func(home.GoalPicked) (string, string) { return "Open the fake", "http://fake.invalid/open" }
	return f
}

// GoalOffers is the one thing the fake offers.
func (f *Fake) GoalOffers() []home.GoalOffer { return []home.GoalOffer{f.offer} }

// Set adds a reading, or replaces the one with the same Ref and person.
func (f *Fake) Set(r home.GoalReading) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r.Detail = maps.Clone(r.Detail)
	for i := range f.readings {
		if f.readings[i].Ref == r.Ref && f.readings[i].PersonID == r.PersonID {
			f.readings[i] = r
			return
		}
	}
	f.readings = append(f.readings, r)
}

// Remove drops every reading with the ref, whoever's it is.
func (f *Fake) Remove(ref string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.readings = slices.DeleteFunc(f.readings, func(r home.GoalReading) bool { return r.Ref == ref })
}

// Since sets the earliest day Read still answers for. The zero day is no limit.
func (f *Fake) Since(day dates.Date) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.since = day
}

// State sets the state every answer carries.
func (f *Fake) State(s home.GoalSourceState) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.state = s
}

// FailNext makes the next Read, and only that one, answer err.
func (f *Fake) FailNext(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failNext = err
}

// Suggest sets the target Suggest proposes.
func (f *Fake) Suggest(q quantity.Quantity) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.suggest = &q
}

// Choices sets what the field with the key lists.
func (f *Fake) Choices(field string, c ...home.GoalChoice) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.choices[field] = slices.Clone(c)
}

// Reads is how many times Read was called, those that failed included.
func (f *Fake) Reads() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reads
}

func (f *Fake) read(_ context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads++
	if err := f.failNext; err != nil {
		f.failNext = nil
		return home.GoalAnswer{}, err
	}
	var out []home.GoalReading
	for _, r := range f.readings {
		if r.On.Between(ask.From, ask.To) && slices.Contains(ask.People, r.PersonID) {
			r.Detail = maps.Clone(r.Detail)
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b home.GoalReading) int {
		return cmp.Or(a.On.Compare(b.On), cmp.Compare(a.Ref, b.Ref), cmp.Compare(a.PersonID, b.PersonID))
	})
	return home.GoalAnswer{Readings: out, State: f.state}, nil
}

func (f *Fake) sinceDay(context.Context, home.GoalPicked) (dates.Date, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.since, nil
}

func (f *Fake) check(context.Context, home.GoalPicked) (home.GoalSourceState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.state, nil
}

func (f *Fake) suggested(context.Context, home.GoalPicked) (quantity.Quantity, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.suggest == nil {
		return 0, false, nil
	}
	return *f.suggest, true, nil
}
