package home

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// What follows is the seam a module offers goals through
// (docs/goals/architecture/04-plugin-seam.md). This package cannot import
// the scoring kernel, so an offer states its shape, direction and the rest
// as plain strings; the constants here have the kernel's and the schema's
// values, and a test in internal/modules holds them equal.

// The values of GoalOffer.Shape.
const (
	// GoalShapeTotal is a number that adds up: miles run, money spent.
	GoalShapeTotal = "total"
	// GoalShapeLevel is a number that stands where it is: a balance, a weight.
	GoalShapeLevel = "level"
)

// The values of GoalOffer.Direction.
const (
	// GoalAtLeast is a total to reach.
	GoalAtLeast = "at_least"
	// GoalAtMost is a total to stay under: a cap.
	GoalAtMost = "at_most"
)

// The values of GoalOffer.Aggregate.
const (
	// GoalLatest is a level read as its newest reading.
	GoalLatest = "latest"
	// GoalBest is a level read as its best reading.
	GoalBest = "best"
)

// The values of GoalOffer.Counting.
const (
	// GoalCountSum is amounts that add up.
	GoalCountSum = "sum"
	// GoalCountDays is distinct days that count, as sessions do.
	GoalCountDays = "days"
)

// The words GoalOffer.Frames may hold.
const (
	// GoalFrameByDate is a goal to finish by a day.
	GoalFrameByDate = "by_date"
	// GoalFrameYear is a goal for the plan's year.
	GoalFrameYear = "year"
	// GoalFrameRepeating is a goal that starts again each period.
	GoalFrameRepeating = "repeating"
	// GoalFrameOpen is a goal with no end.
	GoalFrameOpen = "open"
)

// The words GoalOffer.Periods may hold: how long a repeating goal's window is.
const (
	GoalPeriodDay   = "day"
	GoalPeriodWeek  = "week"
	GoalPeriodMonth = "month"
	GoalPeriodYear  = "year"
)

// The words GoalOffer.Rhythms may hold: the slices a goal is paced by, from
// each scheduled day up to the whole of its window.
const (
	GoalRhythmEach    = "each"
	GoalRhythmDay     = "day"
	GoalRhythmWeek    = "week"
	GoalRhythmMonth   = "month"
	GoalRhythmQuarter = "quarter"
	GoalRhythmYear    = "year"
	GoalRhythmWhole   = "whole"
)

// The words GoalOffer.For may hold.
const (
	// GoalForHousehold is one number that is nobody's: an account.
	GoalForHousehold = "household"
	// GoalForPeople is one number per person: miles run.
	GoalForPeople = "people"
)

// The values of GoalOffer.Hand.
const (
	// GoalHandNone means the module is the only place the number is kept.
	GoalHandNone = "none"
	// GoalHandBeside means entries logged by hand count beside the module's.
	GoalHandBeside = "beside"
)

// GoalAudienceParents is the GoalOffer.Audience that starts the form's "Who
// sees it" on "Parents only".
const GoalAudienceParents = "parents"

// The values of GoalField.Kind.
const (
	// GoalFieldOne is one of a list.
	GoalFieldOne = "one"
	// GoalFieldMany is several of a list.
	GoalFieldMany = "many"
	// GoalFieldSwitch is on or off.
	GoalFieldSwitch = "switch"
)

// The values of GoalSourceState.State.
const (
	// GoalSourceOK means everything that was picked is there.
	GoalSourceOK = "ok"
	// GoalSourcePartial means some of what was picked has gone.
	GoalSourcePartial = "partial"
	// GoalSourceMissing means all of what was picked has gone.
	GoalSourceMissing = "missing"
)

// The bounds of a read.
const (
	// GoalRefMax is the most characters a reading's Ref may have.
	GoalRefMax = 120
	// GoalAskMaxDays is the most days Goals asks for in one read.
	GoalAskMaxDays = 400
	// GoalAnswerMax is the most readings one answer may hold; Goals refuses
	// a longer one whole.
	GoalAnswerMax = 5000
)

// GoalOfferer is a service with things that can become goals.
type GoalOfferer interface {
	GoalOffers() []GoalOffer
}

// GoalOffer is one kind of thing a module can turn into a goal. It is data
// and a few functions over the module's own tables. The module does not know
// whether any goal uses it.
type GoalOffer struct {
	// Key names it for good: "<module id>.<name>", lower-case words joined by
	// underscores, as "money.balance". It is stored on every goal made from
	// it, so it is never renamed once shipped.
	Key string
	// Module is the id of the module that declared it. The registry fills it in.
	Module string
	// Label and Blurb are what the new-goal form shows in its picker.
	Label, Blurb string

	// Shape is GoalShapeTotal or GoalShapeLevel.
	Shape string
	// Direction is GoalAtLeast or GoalAtMost, for a total.
	Direction string
	// Aggregate is GoalLatest or GoalBest, for a level.
	Aggregate string
	// Counting is GoalCountSum (amounts add up) or GoalCountDays (distinct
	// days count, as sessions do), for a total.
	Counting string
	// Unit is what a value is: its kind ("money", "distance", "count"), the
	// word shown after it, how many decimals, and the step.
	Unit GoalUnit

	// For says whose numbers it has: GoalForHousehold (one number, nobody's:
	// an account), GoalForPeople (one per person: miles run), or both.
	For []string
	// Frames, Periods and Rhythms narrow what the form may offer. Empty
	// means everything the shape allows. A number that only exists month by
	// month lists the rhythms from the month up.
	Frames, Periods, Rhythms []string

	// Fields are what a parent picks when making the goal: which account,
	// which categories. What is picked is kept with the goal and handed back
	// on every read. Never a secret, never an amount.
	Fields []GoalField

	// Hand says whether entries logged by hand may sit beside the module's:
	// GoalHandNone (the module is the only place the number is kept) or
	// GoalHandBeside (both count, and a fed entry may take the place of a
	// matching hand entry: Match says how close "matching" is).
	Hand  string
	Match GoalMatch

	// Audience is what the form's "Who sees it" starts on: "" for the form's
	// own default, GoalAudienceParents for "Parents only". A prefill, never
	// a rule: the person making the goal may change it, unless AudienceLocked.
	Audience string
	// AudienceLocked makes Audience a rule and not a prefill: a goal made
	// from the offer is seen by parents only, and Goals refuses to make or
	// widen it beyond them. It needs Audience GoalAudienceParents, and an
	// offer whose unit is money must set it: real amounts go to a parent
	// and nobody else (docs/money/README.md).
	AudienceLocked bool
	// CatchUp says the goal's catch-up switch may be shown. True only for an
	// amount (Counting sum). The switch itself is off until a parent turns it on.
	CatchUp bool
	// Integration is the key of the home.Integration its numbers come from,
	// "" when they are the module's own. Goals reads the platform's state for
	// it to say "Not connected"; it never reads the system.
	Integration string

	// Drawings and Words are optional. Empty, the goal is drawn and worded as
	// its shape's generic type is.
	Drawings []string
	Words    map[string]string

	// Check looks at what was picked and says whether it can be read: when a
	// goal is made or its source changed. Nil when anything picked is fine.
	Check func(ctx context.Context, picked GoalPicked) (GoalSourceState, error)
	// Since is the earliest day Read can still answer for. Nil when there is
	// no limit.
	Since func(ctx context.Context, picked GoalPicked) (dates.Date, error)
	// Read answers every reading it has in a range. It holds the read
	// contract: complete, the same Ref for the same fact on every read, the
	// module's own tables only, the finest grain and never a sum over a
	// week or a month, no viewer, no names, bounded, and the caller's ctx.
	// offertest.Contract checks what a test can.
	Read func(ctx context.Context, ask GoalAsk) (GoalAnswer, error)
	// Suggest proposes a target to copy once into the form. Nil when it has none.
	Suggest func(ctx context.Context, picked GoalPicked) (quantity.Quantity, bool, error)
	// Open is where the number is kept up: "Open in YNAB" and its address.
	// Nil when there is nowhere to send a person.
	Open func(picked GoalPicked) (label, url string)
}

// GoalUnit is what a value of an offer is.
type GoalUnit struct {
	Kind, Label string
	Decimals    int
	Step        quantity.Quantity
}

// GoalField is one thing a parent picks for a goal made from an offer.
type GoalField struct {
	Key, Label, Help string
	// Kind is GoalFieldOne (one of a list), GoalFieldMany (several of a
	// list) or GoalFieldSwitch.
	Kind     string
	Required bool
	// Choices lists what can be picked, for the reader of this request. The
	// module asks kit.Sees before it answers, so nobody is offered a thing
	// they may not see. A choice carries no amount.
	Choices func(ctx context.Context) ([]GoalChoice, error)
}

// GoalChoice is one thing a GoalField can be set to.
type GoalChoice struct {
	Value, Label string
	// Group gathers choices under a heading: a category group.
	Group string
	// Thing is the id of the home.Thing this choice is, when it is one:
	// "money.account.<ref>". One id for one thing, everywhere.
	Thing string
}

// GoalPicked is what was picked for one goal, by field key. Every value is
// a list; one pick is a list of one.
type GoalPicked map[string][]string

// GoalMatch says when a fed entry and a hand entry are the same thing.
type GoalMatch struct {
	// Within is how far apart two values may be and still match. Percent is
	// the same as a share of the fed value. The larger of the two applies.
	// Both zero: Goals' default, one step or ten percent.
	Within  quantity.Quantity
	Percent int
}

// GoalAsk is one request for readings.
type GoalAsk struct {
	Picked GoalPicked
	// People are whose numbers are wanted; a zero id is the household's.
	People []int64
	// From and To are the first and last day wanted, both included.
	From, To dates.Date
}

// GoalReading is one dated value.
type GoalReading struct {
	// Ref is the module's own name for this fact, the same on every read
	// while it is the same fact: "day:2027-03-14", "activity:8841". At most
	// 120 characters. Goals copies it and never reads into it.
	Ref string
	On  dates.Date
	// Value is in thousandths, already turned the way the goal counts: money
	// spent counts up, a debt is its size.
	Value quantity.Quantity
	// PersonID is whose it is; zero for the household's.
	PersonID int64
	// Detail is small extras an entry may show: minutes, reps. Never a payee,
	// a memo or a name.
	Detail map[string]string
}

// GoalAnswer is what a read returned.
type GoalAnswer struct {
	Readings []GoalReading
	State    GoalSourceState
}

// GoalSourceState says whether what was picked is still there.
type GoalSourceState struct {
	// State is GoalSourceOK, GoalSourcePartial (some of what was picked has
	// gone) or GoalSourceMissing (all of it has).
	State string
	// Detail is a sentence a parent can read, with counts and no names:
	// "1 of 5 categories is no longer in the budget."
	Detail string
}

// goalOfferKey is the form of an offer's key: a module's id, a dot, a name.
var goalOfferKey = regexp.MustCompile(`^[a-z][a-z0-9_]{1,30}\.[a-z][a-z0-9_]{1,30}$`)

// The words an offer may use, by the field that holds them.
var (
	goalFrames    = []string{GoalFrameByDate, GoalFrameYear, GoalFrameRepeating, GoalFrameOpen}
	goalPeriods   = []string{GoalPeriodDay, GoalPeriodWeek, GoalPeriodMonth, GoalPeriodYear}
	goalRhythms   = []string{GoalRhythmEach, GoalRhythmDay, GoalRhythmWeek, GoalRhythmMonth, GoalRhythmQuarter, GoalRhythmYear, GoalRhythmWhole}
	goalFor       = []string{GoalForHousehold, GoalForPeople}
	goalUnitKinds = []string{"count", "distance", "weight", "duration", "money", "percent"}
)

// ValidGoalOffer reports the first thing wrong with one offer's form.
func ValidGoalOffer(o GoalOffer) error {
	for _, fault := range []func(GoalOffer) string{
		goalKeyFault, goalShapeFault, goalUnitFault, goalWordsFault, goalReadFault, goalHandFault, goalFieldsFault,
	} {
		if why := fault(o); why != "" {
			return fmt.Errorf("home: goal offer %q: %s", o.Key, why)
		}
	}
	return nil
}

func goalKeyFault(o GoalOffer) string {
	if !goalOfferKey.MatchString(o.Key) {
		return `the key must read "<module id>.<name>" in lower-case words`
	}
	// An offer read straight from a service has no module yet.
	if o.Module != "" && goalKeyModule(o.Key) != o.Module {
		return fmt.Sprintf("the key must start with its module's id, %q", o.Module)
	}
	return ""
}

// goalKeyModule is the first part of an offer's key.
func goalKeyModule(key string) string {
	module, _, _ := strings.Cut(key, ".")
	return module
}

func goalShapeFault(o GoalOffer) string {
	switch o.Shape {
	case GoalShapeTotal:
		if o.Direction != "" && o.Direction != GoalAtLeast && o.Direction != GoalAtMost {
			return fmt.Sprintf("the direction %q is not at_least or at_most", o.Direction)
		}
		if o.Counting != "" && o.Counting != GoalCountSum && o.Counting != GoalCountDays {
			return fmt.Sprintf("the counting %q is not sum or days", o.Counting)
		}
		if o.Aggregate != "" {
			return "an aggregate is for a level, not a total"
		}
	case GoalShapeLevel:
		if o.Aggregate != "" && o.Aggregate != GoalLatest && o.Aggregate != GoalBest {
			return fmt.Sprintf("the aggregate %q is not latest or best", o.Aggregate)
		}
		if o.Direction != "" {
			return "a direction is for a total, not a level"
		}
		if o.Counting != "" {
			return "a counting is for a total, not a level"
		}
	default:
		return fmt.Sprintf("the shape %q is not total or level", o.Shape)
	}
	if o.CatchUp && (o.Shape != GoalShapeTotal || o.Counting != GoalCountSum) {
		return "catch-up needs a total that counts a sum"
	}
	return ""
}

func goalUnitFault(o GoalOffer) string {
	if !slices.Contains(goalUnitKinds, o.Unit.Kind) {
		return fmt.Sprintf("the unit kind %q is not one of %s", o.Unit.Kind, strings.Join(goalUnitKinds, ", "))
	}
	if o.Unit.Step <= 0 {
		return "the unit's step must be more than nothing"
	}
	if o.Unit.Kind == "money" && o.Unit.Decimals != 0 && o.Unit.Decimals != 2 {
		return "money has no decimals or two"
	}
	return ""
}

func goalWordsFault(o GoalOffer) string {
	for _, list := range []struct {
		name         string
		words, known []string
	}{
		{"frame", o.Frames, goalFrames},
		{"period", o.Periods, goalPeriods},
		{"rhythm", o.Rhythms, goalRhythms},
		{"word for whose it is", o.For, goalFor},
	} {
		for _, word := range list.words {
			if !slices.Contains(list.known, word) {
				return fmt.Sprintf("the %s %q is not a known one", list.name, word)
			}
		}
	}
	if len(o.For) == 0 {
		return "it must say whose numbers it has"
	}
	if o.Audience != "" && o.Audience != GoalAudienceParents {
		return fmt.Sprintf("the audience %q is not a known one", o.Audience)
	}
	if o.AudienceLocked && o.Audience != GoalAudienceParents {
		return "a locked audience must be parents"
	}
	if o.Unit.Kind == "money" && !o.AudienceLocked {
		return "an amount of money must lock its audience to parents"
	}
	return ""
}

func goalReadFault(o GoalOffer) string {
	if o.Read == nil {
		return "it has no Read"
	}
	return ""
}

func goalHandFault(o GoalOffer) string {
	if o.Hand != GoalHandNone && o.Hand != GoalHandBeside {
		return fmt.Sprintf("the hand mode %q is not none or beside", o.Hand)
	}
	if o.Hand != GoalHandBeside && o.Match != (GoalMatch{}) {
		return "a match is only for hand entries beside the module's"
	}
	return ""
}

func goalFieldsFault(o GoalOffer) string {
	seen := map[string]bool{}
	for i := range o.Fields {
		f := &o.Fields[i]
		switch {
		case f.Key == "":
			return "a field has no key"
		case seen[f.Key]:
			return fmt.Sprintf("the field %q is listed twice", f.Key)
		case f.Kind != GoalFieldOne && f.Kind != GoalFieldMany && f.Kind != GoalFieldSwitch:
			return fmt.Sprintf("the field %q has the kind %q, which is not one, many or switch", f.Key, f.Kind)
		case f.Kind != GoalFieldSwitch && f.Choices == nil:
			return fmt.Sprintf("the field %q has no Choices", f.Key)
		}
		seen[f.Key] = true
	}
	return ""
}

// ValidGoalOffers checks a whole list: each offer, that no key is listed
// twice, that each key's first part is its Module, and that an Integration
// it names is one the same module declared.
func ValidGoalOffers(offers []GoalOffer, integrations []Integration) error {
	seen := map[string]bool{}
	for i := range offers {
		o := &offers[i]
		if err := ValidGoalOffer(*o); err != nil {
			return err
		}
		if seen[o.Key] {
			return fmt.Errorf("home: goal offer %q: the key is listed twice", o.Key)
		}
		seen[o.Key] = true
		// ValidGoalOffer lets an empty Module by; in a list every offer has one.
		if goalKeyModule(o.Key) != o.Module {
			return fmt.Errorf("home: goal offer %q: the key must start with its module's id, %q", o.Key, o.Module)
		}
		if o.Integration == "" {
			continue
		}
		own := slices.ContainsFunc(integrations, func(each Integration) bool {
			return each.Key == o.Integration && each.Module == o.Module
		})
		if !own {
			return fmt.Errorf("home: goal offer %q: the integration %q is not one its module declares", o.Key, o.Integration)
		}
	}
	return nil
}

// LiveGoalOffers is the offers whose module is switched on.
func LiveGoalOffers(ctx context.Context, d Deps) ([]GoalOffer, error) {
	if d.Src == nil || len(d.Src.GoalOffers) == 0 {
		return nil, nil
	}
	switches, err := d.DB.ModuleSwitches(ctx)
	if err != nil {
		return nil, fmt.Errorf("home: read module switches: %w", err)
	}
	out := make([]GoalOffer, 0, len(d.Src.GoalOffers))
	for i := range d.Src.GoalOffers {
		on, switched := switches[d.Src.GoalOffers[i].Module]
		if !switched || on {
			out = append(out, d.Src.GoalOffers[i])
		}
	}
	return out, nil
}
