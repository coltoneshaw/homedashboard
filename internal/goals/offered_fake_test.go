package goals_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// The fake module the seam's tests offer goals from. Its id and keys are
// literals here, which only a test may hold (04-plugin-seam.md section 9).
const (
	plantsID = "plants"
	// waterings is a total of days, the household's, logged by hand beside.
	waterings = "plants.waterings"
	// liters is a total that adds up, anyone's, logged by hand beside; the
	// form starts its "Who sees it" on parents.
	liters = "plants.liters"
	// rain is a total the module alone keeps: nothing is logged by hand.
	rain = "plants.rain"
	// spend is an amount of money: only parents may see a goal of it, so it
	// is not offered until Goals can write that rule.
	spend = "plants.spend"
)

// plants is a module that offers goals and answers whatever a test put in
// it. It imports nothing of Goals.
type plants struct {
	mu       sync.Mutex
	readings map[string][]home.GoalReading // by offer key
	state    home.GoalSourceState
	since    dates.Date
	failNext error
	reads    int
	// raw answers every reading put in, whatever was asked: a module that
	// breaks the read contract.
	raw bool
	// choicesBy is whether the last reader asked for choices was a parent.
	choicesBy []bool
}

func newPlants() *plants {
	return &plants{readings: map[string][]home.GoalReading{}, state: home.GoalSourceState{State: home.GoalSourceOK}}
}

// set puts readings in for an offer, in place of what it had.
func (p *plants) set(key string, r ...home.GoalReading) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.readings[key] = r
}

// fail makes the next read answer err.
func (p *plants) fail(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.failNext = err
}

// readCount is how many times Read was called.
func (p *plants) readCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.reads
}

// plantField is the one field each offer but rain has: which plant.
func (p *plants) plantField() []home.GoalField {
	return []home.GoalField{{Key: "plant", Label: "Plant", Help: "Which plant.", Kind: home.GoalFieldOne, Required: true, Choices: p.choices}}
}

// GoalOffers are the fake's four offers.
func (p *plants) GoalOffers() []home.GoalOffer {
	count := home.GoalUnit{Kind: "count", Label: "times", Step: quantity.Whole(1)}
	return []home.GoalOffer{
		{
			Key: waterings, Label: "Times a plant was watered", Blurb: "Days a plant got water.",
			Shape: home.GoalShapeTotal, Direction: home.GoalAtLeast, Counting: home.GoalCountDays, Unit: count,
			For: []string{home.GoalForHousehold}, Fields: p.plantField(), Hand: home.GoalHandBeside,
			Check: p.check, Since: p.sinceOf, Suggest: p.suggest, Open: open, Read: p.reader(waterings),
		},
		{
			Key: liters, Label: "Liters poured", Blurb: "Water poured, by whoever poured it.",
			Shape: home.GoalShapeTotal, Direction: home.GoalAtLeast, Counting: home.GoalCountSum,
			Unit: home.GoalUnit{Kind: "count", Label: "liters", Step: quantity.Whole(1)},
			For:  []string{home.GoalForHousehold, home.GoalForPeople}, Fields: p.plantField(), Hand: home.GoalHandBeside,
			Audience: home.GoalAudienceParents, Read: p.reader(liters),
		},
		{
			Key: rain, Label: "Rain", Blurb: "Rain the garden got.", Shape: home.GoalShapeTotal,
			Direction: home.GoalAtLeast, Counting: home.GoalCountSum, Unit: count,
			For: []string{home.GoalForHousehold}, Hand: home.GoalHandNone, Read: p.reader(rain),
		},
		{
			Key: spend, Label: "Spent on plants", Blurb: "What the plants cost.", Shape: home.GoalShapeTotal,
			Direction: home.GoalAtMost, Counting: home.GoalCountSum,
			Unit: home.GoalUnit{Kind: "money", Label: "$", Decimals: 2, Step: quantity.Quantity(10)},
			For:  []string{home.GoalForHousehold}, Hand: home.GoalHandNone,
			Audience: home.GoalAudienceParents, AudienceLocked: true, Read: p.reader(spend),
			Fields: []home.GoalField{{Key: "plant", Label: "Plant", Help: "Which plant.", Kind: home.GoalFieldOne, Choices: p.choices}},
		},
	}
}

// choices are the plants, the hidden one only for a parent: the module asks
// what the reader may see itself.
func (p *plants) choices(ctx context.Context) ([]home.GoalChoice, error) {
	parent := auth.From(ctx).Parent()
	p.mu.Lock()
	p.choicesBy = append(p.choicesBy, parent)
	p.mu.Unlock()
	out := []home.GoalChoice{{Value: "fern", Label: "Fern", Thing: "plants.plant.fern"}, {Value: "gone", Label: "Gone"}}
	if parent {
		out = append(out, home.GoalChoice{Value: "cactus", Label: "Secret cactus", Group: "Indoors", Thing: "plants.plant.cactus"})
	}
	return out, nil
}

func (p *plants) check(_ context.Context, picked home.GoalPicked) (home.GoalSourceState, error) {
	if slices.Contains(picked["plant"], "gone") {
		return home.GoalSourceState{State: home.GoalSourceMissing, Detail: "That plant is no longer here."}, nil
	}
	return home.GoalSourceState{State: home.GoalSourceOK}, nil
}

func (p *plants) sinceOf(context.Context, home.GoalPicked) (dates.Date, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.since, nil
}

func (p *plants) suggest(context.Context, home.GoalPicked) (quantity.Quantity, bool, error) {
	return quantity.Whole(3), true, nil
}

func open(picked home.GoalPicked) (label, url string) {
	return "Open the garden", "https://garden.test/" + picked["plant"][0]
}

// reader answers the readings put in for an offer that fall in the range
// and belong to someone asked for.
func (p *plants) reader(key string) func(context.Context, home.GoalAsk) (home.GoalAnswer, error) {
	return func(_ context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
		p.mu.Lock()
		defer p.mu.Unlock()
		p.reads++
		if err := p.failNext; err != nil {
			p.failNext = nil
			return home.GoalAnswer{}, err
		}
		answer := home.GoalAnswer{State: p.state}
		for _, r := range p.readings[key] {
			if p.raw || (r.On.Between(ask.From, ask.To) && slices.Contains(ask.People, r.PersonID)) {
				answer.Readings = append(answer.Readings, r)
			}
		}
		return answer, nil
	}
}

// garden is a world with Goals and the fake module in it.
type garden struct {
	*world
	t      *testing.T
	plants *plants
	goals  *goals.Service
}

// newGarden starts a server with Goals and the fake module, on today.
func newGarden(t *testing.T, today dates.Date) *garden {
	t.Helper()
	g := &garden{t: t, plants: newPlants()}
	g.world = newWorld(t, today, apitest.WithModules(func(deps home.Deps) []modules.Module {
		g.goals = goals.New(deps.For("goals"))
		return []modules.Module{
			{ID: "goals", Name: "Goals", About: "Goals.", Services: []any{g.goals}},
			{ID: plantsID, Name: "Plants", About: "Which plants want water.", Services: []any{g.plants}},
		}
	}))
	return g
}

// job is the job that reads the sources.
func (g *garden) job(t *testing.T) worker.Job {
	t.Helper()
	for _, job := range g.env.Modules.Jobs() {
		if job.Name == "goals.sources" {
			return job
		}
	}
	t.Fatal("no job goals.sources")
	return worker.Job{}
}

// run runs the job once.
func (g *garden) run(t *testing.T) {
	t.Helper()
	if err := g.job(t).Run(t.Context()); err != nil {
		t.Fatal(err)
	}
}

// offer is one of the fake's offers as the registry holds it, its module set.
func (g *garden) offer(t *testing.T, key string) home.GoalOffer {
	t.Helper()
	for _, o := range g.env.Src.GoalOffers {
		if o.Key == key {
			return o
		}
	}
	t.Fatalf("no offer %s", key)
	return home.GoalOffer{}
}

// reading is one reading of the household's.
func reading(ref string, on dates.Date, value int64) home.GoalReading {
	return home.GoalReading{Ref: ref, On: on, Value: quantity.Whole(value)}
}

// errDown is a module that cannot answer now.
var errDown = errors.New("the plants are not answering")
