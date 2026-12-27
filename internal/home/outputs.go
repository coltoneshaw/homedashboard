package home

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// What follows is the one list of what modules give: each Output is a
// number a tile or a goal can read, with one label that says what it is,
// whose it is and who may read it. A goal offer (GoalOffer) is an output
// with what only Goals needs beside it.

// The values of Output.Kind. A number is the only kind built so far.
const (
	// OutputNumber is a number: miles run, a balance.
	OutputNumber = "number"
)

// The windows a tile may read a total over: today, this week (from Monday),
// this month and this year, in the household's time.
const (
	// WindowToday is today.
	WindowToday = "today"
	// WindowWeek is this week, from Monday.
	WindowWeek = "week"
	// WindowMonth is this month.
	WindowMonth = "month"
	// WindowYear is this year.
	WindowYear = "year"
)

// OutputWindows are the windows a total may be read over, in order.
var OutputWindows = []string{WindowToday, WindowWeek, WindowMonth, WindowYear}

// The values of Output.Goal: whether a goal can be made from the output.
const (
	// OutputGoalNo is an output no goal can be made from.
	OutputGoalNo = "no"
	// OutputGoalYes is an output a goal can be made from, seen by whoever
	// the person making it chooses.
	OutputGoalYes = "yes"
	// OutputGoalLocked is an output a goal can be made from that only the
	// parents may see: Goals locks it to them when it is made, and refuses
	// to widen it.
	OutputGoalLocked = "locked"
)

// Outputter is a service with outputs that are not goal offers. A service's
// goal offers are outputs already and are not listed here again.
type Outputter interface {
	Outputs() []Output
}

// Output is one thing a module gives that another screen can read: a number
// a tile shows or a goal follows. It is data and a few functions over the
// module's own tables. The module does not know who reads it.
type Output struct {
	// Key names it for good: "<module id>.<name>", lower-case words joined by
	// underscores, as "money.balance". It is stored with every goal and tile
	// made from it, so it is never renamed once shipped.
	Key string
	// Module is the id of the module that declared it. The registry fills it in.
	Module string
	// Label and Blurb are what a picker shows.
	Label, Blurb string
	// Kind is what it is: OutputNumber.
	Kind string

	// For says whose numbers it has: GoalForHousehold (one number, nobody's:
	// an account), GoalForPeople (one per person: miles run), or both.
	For []string
	// Fields are what is picked when it is used: which account, which
	// categories. What is picked is kept and handed back on every read.
	// Never a secret, never an amount. Each choice names the home.Thing it
	// is, and is offered only to a reader who may see that thing.
	Fields []GoalField

	// Reveals is every chain of home.Thing ids that reading the output for
	// what was picked and for a person (zero for the household's) is about:
	// each a thing's id and then the id of each thing it is in, nearest
	// first, as kit.Sight.Can takes it. The chain a pick's choice was
	// filtered by is the chain it reveals. The platform takes each chain's
	// open default from its first thing's home.Thing.Open and asks the
	// viewer's sight about it; all must pass. An id the module does not list
	// in its Things answers no, and so does an answer with no chain. It is
	// required: an output without it is refused at start.
	Reveals func(ctx context.Context, picked GoalPicked, person int64) ([][]string, error)
	// ParentsOnly sends live reads to a parent and nobody else, whatever
	// Reveals says. An output whose unit is money must set it.
	ParentsOnly bool
	// Goal says whether a goal can be made from it: OutputGoalNo,
	// OutputGoalYes or OutputGoalLocked. It must be stated. An output whose
	// unit is money is never OutputGoalYes.
	Goal string
	// GivesStatus says the output's Now gives a status (a tone and words),
	// so a tile can show only when it needs attention. An output that never
	// gives one leaves it false. When true, Now must give a status.
	GivesStatus bool
	// Integrations are the keys of the home.Integrations its numbers can
	// come from, any one of them; empty when they are the module's own.
	// Each is one its module declares.
	Integrations []string

	// Check looks at what was picked and says whether it can be read: when a
	// goal is made or its source changed. Nil when anything picked is fine.
	Check func(ctx context.Context, picked GoalPicked) (GoalSourceState, error)
	// Since is the earliest day Read can still answer for. Nil when there is
	// no limit.
	Since func(ctx context.Context, picked GoalPicked) (dates.Date, error)
	// Open is where the number is kept up: "Open in YNAB" and its address.
	// Nil when there is nowhere to send a person.
	Open func(picked GoalPicked) (label, url string)
	// OldLink reads a tile link saved before outputs, a plain string such as
	// "money.category.<ref>", and says what it picks of this output. False
	// when the string is not one of this output's. Nil for an output that
	// never had one. Kept for good: saved boards are never rewritten.
	OldLink func(link string) (GoalPicked, bool)

	// Number is what a number output is.
	Number
}

// Number is what an output of the kind OutputNumber is.
type Number struct {
	// Unit is what a value is: its kind ("money", "distance", "count"), the
	// word shown after it, how many decimals, and the step.
	Unit GoalUnit
	// Shape is GoalShapeTotal or GoalShapeLevel.
	Shape string
	// Counting is GoalCountSum (amounts add up) or GoalCountDays (distinct
	// days count, as sessions do), for a total.
	Counting string
	// Aggregate is GoalLatest or GoalBest, for a level.
	Aggregate string
	// Read answers every reading it has in a range. It holds the read
	// contract: complete, the same Ref for the same fact on every read, the
	// module's own tables only, the finest grain and never a sum over a
	// week or a month, no viewer, no names, bounded, and the caller's ctx.
	// offertest.Contract checks what a test can. Optional for an output;
	// a goal offer needs it.
	Read func(ctx context.Context, ask GoalAsk) (GoalAnswer, error)
	// Now answers the number as it stands, for a tile. A level needs it; a
	// total may leave it out. It is asked only for a reader the platform has
	// let through (kit.MayRead), and answers about the pick alone.
	Now func(ctx context.Context, ask NowAsk) (NowAnswer, error)
	// Months answers a value for each month it has, oldest first, this month
	// last, for a chart. Asked only for a reader the platform has let
	// through, as Now is. It is never fed to a goal. Optional.
	Months func(ctx context.Context, ask NowAsk) ([]MonthValue, error)
	// DayWords are the words for the facts under its day squares
	// (DayFacts), for an output read by day. Nil gives DefaultDayWords.
	DayWords *DayWords
}

// MonthValue is one month of Number.Months.
type MonthValue struct {
	// Month is the month's first day.
	Month dates.Date
	// Value is in thousandths, as NowAnswer.Value.
	Value quantity.Quantity
}

// ResolveOldLink is the output and the pick an old tile link stands for:
// the first output whose OldLink takes it. False when none does.
func ResolveOldLink(outputs []Output, link string) (*Output, GoalPicked, bool) {
	for i := range outputs {
		if outputs[i].OldLink == nil {
			continue
		}
		if picked, ok := outputs[i].OldLink(link); ok {
			return &outputs[i], picked, true
		}
	}
	return nil, nil, false
}

// The standings a NowAnswer may have.
const (
	// NowOK is a number that is current.
	NowOK = "ok"
	// NowStale is a number from before the outside system stopped answering.
	NowStale = "stale"
	// NowEmpty is a number with nothing counted yet: no readings in the
	// window, never a zero that looks real.
	NowEmpty = "empty"
	// NowPartial is a number counted from some of what was picked.
	NowPartial = "partial"
)

// NowAsk is what a tile asks of Number.Now.
type NowAsk struct {
	Picked GoalPicked
	// Person is whose number is wanted; zero is the household's.
	Person int64
}

// NowAnswer is a number as it stands.
type NowAnswer struct {
	// Name says what it is, with the pick in it: "Savings".
	Name string
	// Value is in thousandths, turned the way a goal counts it.
	Value quantity.Quantity
	// Standing is NowOK or NowStale.
	Standing string
	// AsOf is when the value was last known to be right.
	AsOf time.Time
	// Words is a short line beside the number, "of the limit used"; empty
	// for none.
	Words string
	// Status is the number's tone and words, or nil when it gives none. An
	// output that sets Output.GivesStatus always gives one.
	Status *NowStatus
}

// NowStatus is how a number stands in a tone and a few words.
type NowStatus struct {
	// Tone is NowToneQuiet, NowToneGood, NowToneAttention or NowToneAlert.
	Tone string
	// Words say it: "Low".
	Words string
}

// The tones a NowStatus may have.
const (
	// NowToneQuiet is a number that needs nothing.
	NowToneQuiet = "quiet"
	// NowToneGood is a number that has done what it was for.
	NowToneGood = "good"
	// NowToneAttention is a number worth a look.
	NowToneAttention = "attention"
	// NowToneAlert is a number that needs action.
	NowToneAlert = "alert"
)

// outputGoals are the words Output.Goal may hold.
var outputGoals = []string{OutputGoalNo, OutputGoalYes, OutputGoalLocked}

// outputFaults are the checks on one output's form, in the order they run.
var outputFaults = []func(*Output) string{
	outputKeyFault, outputKindFault, numberFault, outputForFault, outputRevealsFault, outputGoalFault, outputFieldsFault,
}

// ValidOutput reports the first thing wrong with one output's form.
func ValidOutput(o *Output) error {
	for _, fault := range outputFaults {
		if why := fault(o); why != "" {
			return fmt.Errorf("home: output %q: %s", o.Key, why)
		}
	}
	return nil
}

func outputKeyFault(o *Output) string {
	if !goalOfferKey.MatchString(o.Key) {
		return `the key must read "<module id>.<name>" in lower-case words`
	}
	// An output read straight from a service has no module yet.
	if o.Module != "" && outputKeyModule(o.Key) != o.Module {
		return fmt.Sprintf("the key must start with its module's id, %q", o.Module)
	}
	return ""
}

// outputKeyModule is the first part of an output's key.
func outputKeyModule(key string) string {
	module, _, _ := strings.Cut(key, ".")
	return module
}

func outputKindFault(o *Output) string {
	if o.Kind != OutputNumber {
		return fmt.Sprintf("the kind %q is not number", o.Kind)
	}
	return ""
}

func numberFault(o *Output) string {
	n := &o.Number
	switch n.Shape {
	case GoalShapeTotal:
		if n.Counting != "" && n.Counting != GoalCountSum && n.Counting != GoalCountDays {
			return fmt.Sprintf("the counting %q is not sum or days", n.Counting)
		}
		if n.Aggregate != "" {
			return "an aggregate is for a level, not a total"
		}
	case GoalShapeLevel:
		if n.Aggregate != "" && n.Aggregate != GoalLatest && n.Aggregate != GoalBest {
			return fmt.Sprintf("the aggregate %q is not latest or best", n.Aggregate)
		}
		if n.Counting != "" {
			return "a counting is for a total, not a level"
		}
	default:
		return fmt.Sprintf("the shape %q is not total or level", n.Shape)
	}
	if !slices.Contains(goalUnitKinds, n.Unit.Kind) {
		return fmt.Sprintf("the unit kind %q is not one of %s", n.Unit.Kind, strings.Join(goalUnitKinds, ", "))
	}
	if n.Unit.Kind == "count" && n.Unit.LabelOne == "" {
		return "a count needs the word for one, as in job and jobs"
	}
	if n.Unit.Step <= 0 {
		return "the unit's step must be more than nothing"
	}
	if n.Unit.Kind == "money" && n.Unit.Decimals != 0 && n.Unit.Decimals != 2 {
		return "money has no decimals or two"
	}
	if w := n.DayWords; w != nil && (w.Weekday == nil || w.Biggest == nil || w.Less == "" || w.More == "" || w.Same == "") {
		return "its day words must say every fact"
	}
	return ""
}

func outputForFault(o *Output) string {
	for _, word := range o.For {
		if !slices.Contains(goalFor, word) {
			return fmt.Sprintf("the word for whose it is %q is not a known one", word)
		}
	}
	if len(o.For) == 0 {
		return "it must say whose numbers it has"
	}
	return ""
}

func outputRevealsFault(o *Output) string {
	if o.Reveals == nil {
		return "it has no Reveals"
	}
	return ""
}

func outputGoalFault(o *Output) string {
	if !slices.Contains(outputGoals, o.Goal) {
		return fmt.Sprintf("the goal %q is not no, yes or locked", o.Goal)
	}
	// A goal fed by an output of Goals itself would feed on its own numbers.
	if outputKeyModule(o.Key) == "goals" && o.Goal != OutputGoalNo {
		return "an output of goals may not make a goal: its Goal must be no"
	}
	if o.Unit.Kind == "money" {
		// Real amounts go to a parent and nobody else (docs/money/README.md).
		if !o.ParentsOnly {
			return "an amount of money must be for parents only"
		}
		if o.Goal == OutputGoalYes {
			return "an amount of money must lock a goal made from it to parents"
		}
	}
	return ""
}

func outputFieldsFault(o *Output) string {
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

// ValidOutputs checks the whole list: each output, that no key is listed
// twice, that each key's first part is its Module, and that every
// integration it names is one the same module declared. The registry runs
// it at start and refuses to start on an error.
func ValidOutputs(outputs []Output, integrations []Integration) error {
	seen := map[string]bool{}
	for i := range outputs {
		o := &outputs[i]
		if err := ValidOutput(o); err != nil {
			return err
		}
		if seen[o.Key] {
			return fmt.Errorf("home: output %q: the key is listed twice", o.Key)
		}
		seen[o.Key] = true
		// ValidOutput lets an empty Module by; in a list every output has one.
		if outputKeyModule(o.Key) != o.Module {
			return fmt.Errorf("home: output %q: the key must start with its module's id, %q", o.Key, o.Module)
		}
		for _, key := range o.Integrations {
			own := slices.ContainsFunc(integrations, func(each Integration) bool {
				return each.Key == key && each.Module == o.Module
			})
			if !own {
				return fmt.Errorf("home: output %q: the integration %q is not one its module declares", o.Key, key)
			}
		}
	}
	return nil
}

// LiveOutputs is the outputs whose module is switched on.
func LiveOutputs(ctx context.Context, d Deps) ([]Output, error) {
	if d.Src == nil {
		return nil, nil
	}
	return live(ctx, d, d.Src.Outputs, func(o *Output) string { return o.Module })
}

// live is the entries of list whose module is switched on, in a list of
// the caller's own. It reads no switch when the list is empty.
func live[T any](ctx context.Context, d Deps, list []T, module func(*T) string) ([]T, error) {
	if len(list) == 0 {
		return nil, nil
	}
	switches, err := Switches(ctx, d)
	if err != nil {
		return nil, err
	}
	out := make([]T, 0, len(list))
	for i := range list {
		on, switched := switches[module(&list[i])]
		if !switched || on {
			out = append(out, list[i])
		}
	}
	return out, nil
}
