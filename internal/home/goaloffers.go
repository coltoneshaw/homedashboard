package home

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"time"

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

// GoalAudienceParents is the audience GET /goal-types says of an offer whose
// Goal is OutputGoalLocked: the form's "Who sees it" is "Parents only" and
// cannot be changed.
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

// GoalOffer is one kind of thing a module can turn into a goal: an Output,
// with its label and number, and what only Goals needs beside it. The module
// does not know whether any goal uses it. Its Output is in the list of
// outputs too; the registry puts it there.
type GoalOffer struct {
	Output

	// Direction is GoalAtLeast or GoalAtMost, for a total.
	Direction string
	// Frames, Periods and Rhythms narrow what the form may offer. Empty
	// means everything the shape allows. A number that only exists month by
	// month lists the rhythms from the month up.
	Frames, Periods, Rhythms []string

	// Hand says whether entries logged by hand may sit beside the module's:
	// GoalHandNone (the module is the only place the number is kept) or
	// GoalHandBeside (both count, and a fed entry may take the place of a
	// matching hand entry: Match says how close "matching" is).
	Hand  string
	Match GoalMatch

	// CatchUp says the goal's catch-up switch may be shown. True only for an
	// amount (Counting sum). The switch itself is off until a parent turns it on.
	CatchUp bool

	// Drawings and Words are optional. Empty, the goal is drawn and worded as
	// its shape's generic type is.
	Drawings []string
	Words    map[string]string

	// Suggest proposes a target to copy once into the form. Nil when it has none.
	Suggest func(ctx context.Context, picked GoalPicked) (quantity.Quantity, bool, error)
}

// GoalUnit is what a value of an offer is.
type GoalUnit struct {
	Kind, Label string
	// LabelOne is the word for exactly one ("job"); Label is the word for
	// many ("jobs"). Empty when both are the same word. A count has one.
	LabelOne string
	Decimals int
	Step     quantity.Quantity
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
	// Tag is the module's own word for what sort of choice it is, for a
	// picker to filter by when one field holds several sorts: "pot" or
	// "limit". Empty for none.
	Tag string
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
	// AsOf is when the numbers were last current, set only while the
	// outside system they come from is not answering: the last time it
	// did. Zero means they are current. A module takes it from the same
	// place its own stale numbers on a tile take theirs.
	AsOf time.Time
	// AsOfFrom is the outside system's own name, for a parent's sentence
	// while AsOf is set. Empty means the module's title.
	AsOfFrom string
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
	goalFrames  = []string{GoalFrameByDate, GoalFrameYear, GoalFrameRepeating, GoalFrameOpen}
	goalPeriods = []string{GoalPeriodDay, GoalPeriodWeek, GoalPeriodMonth, GoalPeriodYear}
	goalRhythms = []string{GoalRhythmEach, GoalRhythmDay, GoalRhythmWeek, GoalRhythmMonth, GoalRhythmQuarter, GoalRhythmYear, GoalRhythmWhole}
	goalFor     = []string{GoalForHousehold, GoalForPeople}
	// goalUnitKinds are the kinds a number's unit may be.
	goalUnitKinds = []string{"count", "distance", "weight", "duration", "money", "percent"}
)

// ValidGoalOffer reports the first thing wrong with one offer's form: its
// output's, then what only Goals reads.
func ValidGoalOffer(o GoalOffer) error {
	if err := ValidOutput(&o.Output); err != nil {
		return err
	}
	for _, fault := range []func(*GoalOffer) string{goalOutputFault, goalShapeFault, goalWordsFault, goalHandFault} {
		if why := fault(&o); why != "" {
			return fmt.Errorf("home: goal offer %q: %s", o.Key, why)
		}
	}
	return nil
}

func goalOutputFault(o *GoalOffer) string {
	if o.Goal == OutputGoalNo {
		return "an offer's output must say a goal can be made from it"
	}
	if o.Read == nil {
		return "it has no Read"
	}
	return ""
}

func goalShapeFault(o *GoalOffer) string {
	if o.Direction != "" {
		if o.Shape != GoalShapeTotal {
			return "a direction is for a total, not a level"
		}
		if o.Direction != GoalAtLeast && o.Direction != GoalAtMost {
			return fmt.Sprintf("the direction %q is not at_least or at_most", o.Direction)
		}
	}
	if o.CatchUp && (o.Shape != GoalShapeTotal || o.Counting != GoalCountSum) {
		return "catch-up needs a total that counts a sum"
	}
	return ""
}

func goalWordsFault(o *GoalOffer) string {
	for _, list := range []struct {
		name         string
		words, known []string
	}{
		{"frame", o.Frames, goalFrames},
		{"period", o.Periods, goalPeriods},
		{"rhythm", o.Rhythms, goalRhythms},
	} {
		for _, word := range list.words {
			if !slices.Contains(list.known, word) {
				return fmt.Sprintf("the %s %q is not a known one", list.name, word)
			}
		}
	}
	return ""
}

func goalHandFault(o *GoalOffer) string {
	if o.Hand != GoalHandNone && o.Hand != GoalHandBeside {
		return fmt.Sprintf("the hand mode %q is not none or beside", o.Hand)
	}
	if o.Hand != GoalHandBeside && o.Match != (GoalMatch{}) {
		return "a match is only for hand entries beside the module's"
	}
	return ""
}

// ValidGoalOffers checks each offer of a list for what only Goals reads.
// The list's outputs, keys and integrations are checked by ValidOutputs.
func ValidGoalOffers(offers []GoalOffer) error {
	for i := range offers {
		if err := ValidGoalOffer(offers[i]); err != nil {
			return err
		}
	}
	return nil
}

// LiveGoalOffers is the offers whose module is switched on.
func LiveGoalOffers(ctx context.Context, d Deps) ([]GoalOffer, error) {
	if d.Src == nil {
		return nil, nil
	}
	return live(ctx, d, d.Src.GoalOffers, func(o *GoalOffer) string { return o.Module })
}
