package wire

import "time"

// OutputList is the answer of GET /outputs: the outputs this reader may
// pick for a tile, each with its fields' choices already cut down to what
// this reader may see.
type OutputList struct {
	Outputs []Output `json:"outputs"`
}

// Output is one number a module gives that a tile can follow, as the
// picker shows it.
type Output struct {
	// Key names it for good: "<module id>.<name>". A tile keeps it.
	Key string `json:"key"`
	// Module is the id of the module that gives it.
	Module string `json:"module"`
	Label  string `json:"label"`
	Blurb  string `json:"blurb"`
	// Kind is what it is. A number is the only kind so far.
	Kind string `json:"kind" enum:"number" tstype:"'number'"`
	// For says whose numbers it has: the household's (one number, nobody's),
	// each person's, or both.
	For []string `json:"for" enum:"household,people" tstype:"('household' | 'people')[]"`
	// PersonIDs is the active people, in the family's order, this reader may
	// read the output for, with nothing picked. Left out for an output that
	// has only the household's number.
	PersonIDs []int64 `json:"personIds,omitempty"`
	// IsParentsOnly is true when only a parent may read it. Only a parent is
	// sent one.
	IsParentsOnly bool `json:"isParentsOnly"`
	// Fields are what is picked when a tile follows it.
	Fields []OutputField `json:"fields"`
	Unit   GoalUnit      `json:"unit"`
	// Shape is total (adds up over a window) or level (stands at a value).
	Shape string `json:"shape" enum:"total,level" tstype:"'total' | 'level'"`
	// Windows are the windows a tile may pick: today, this week, this month
	// or this year for a total, none for a level, which reads as it stands.
	Windows []string `json:"windows" enum:"today,week,month,year" tstype:"('today' | 'week' | 'month' | 'year')[]"`
	// IsByDay is true when it can answer a week or a month day by day
	// (OutputAsk.ByDay): a total the platform adds up from its readings.
	IsByDay bool `json:"isByDay"`
}

// OutputField is one thing a reader picks for a tile that follows an output.
type OutputField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Help  string `json:"help"`
	// Kind is one of a list, several of a list, or a switch.
	Kind       string `json:"kind" enum:"one,many,switch" tstype:"'one' | 'many' | 'switch'"`
	IsRequired bool   `json:"isRequired"`
	// Choices are what this reader may pick; empty for a switch.
	Choices []GoalChoice `json:"choices"`
}

// OutputAsk is one tile's ask in GET /outputs/read, sent as JSON in one
// `ask` query value: which output, what was picked, for whom and over which
// window. A tile link saved before outputs, a plain string such as
// "money.category.<id>" or "money.flow", is sent as the key with nothing
// picked: the output's module reads it, for good.
type OutputAsk struct {
	// Key is the output's key, as GET /outputs sends it, or an old tile
	// link.
	Key string `json:"key" minLength:"3" maxLength:"64"`
	// Picked is what was picked for its fields.
	Picked GoalPicked `json:"picked,omitempty"`
	// PersonID is whose number it is; 0 or left out for the household's.
	PersonID int64 `json:"personId,omitempty" minimum:"0"`
	// Window is what a total is read over; left out for a level.
	Window string `json:"window,omitempty" enum:"today,week,month,year" tstype:"'today' | 'week' | 'month' | 'year'"`
	// ByDay asks for the window day by day as well (OutputAnswer.Days):
	// only of an output whose IsByDay is true, over a week or a month.
	ByDay bool `json:"byDay,omitempty"`
}

// OutputReadList is the answer of GET /outputs/read: one answer for each
// ask, in the order they were sent.
type OutputReadList struct {
	Answers []OutputAnswer `json:"answers"`
}

// OutputAnswer is one output's number for one ask, with how it stands.
type OutputAnswer struct {
	// Key is the ask's key, as it was sent.
	Key string `json:"key"`
	// Standing is how the answer stands: ok (the number), empty (nothing
	// yet, not 0), stale (the last number, from asOf, because its outside
	// system is not answering), partial (part of what was picked is gone),
	// failed (it did not answer: try again) or unavailable (switched off,
	// removed, or not for this reader).
	Standing string `json:"standing" enum:"ok,empty,stale,partial,failed,unavailable" tstype:"'ok' | 'empty' | 'stale' | 'partial' | 'failed' | 'unavailable'"`
	// Name is what the number is, with the pick in it: "Groceries budget".
	// Empty when failed or unavailable.
	Name string `json:"name"`
	// Unit is what the value is in; null when there is no value.
	Unit *GoalUnit `json:"unit,omitempty"`
	// ValueMilli is the number in thousandths: set when ok, stale or partial.
	ValueMilli *int64 `json:"valueMilli,omitempty"`
	// OfMilli is what it is out of, when there is such a thing.
	OfMilli *int64 `json:"ofMilli,omitempty"`
	// Words is a short line the module says beside it; empty for none.
	Words string `json:"words"`
	// Status is how it is going, when the module says.
	Status *OutputStatus `json:"status,omitempty"`
	// AsOf is when the number was true: set when stale, and when the module
	// says.
	AsOf *time.Time `json:"asOf,omitempty"`
	// Reason says why it is unavailable, to a parent alone: off (its module
	// is switched off) or gone (no such output, or no such person). Empty
	// for anyone else, who is told the same sentence for all of them.
	Reason string `json:"reason,omitempty" enum:"off,gone" tstype:"'off' | 'gone'"`
	// Detail is the sentence for failed and unavailable; empty otherwise.
	Detail string `json:"detail"`
	// Days is the window day by day, oldest first, from its first day to
	// today in the household's time, a day with nothing at 0. No day after
	// today is sent: a tile's total is so far.
	// Sent only when ByDay was asked and the standing is ok, stale or
	// partial; the days of a sum add up to ValueMilli.
	Days []OutputDay `json:"days,omitempty"`
	// Months is a value for each month the output keeps, oldest first, this
	// month last, for a chart. Sent only by an output that has months, when
	// the standing is ok, stale or partial.
	Months []OutputMonth `json:"months,omitempty"`
	// Facts are what the days say, in words, for under the day squares: at
	// most one of each label, in the order weekday, week, biggest, a fact
	// with nothing to say left out. Sent only with Days.
	Facts []OutputFact `json:"facts,omitempty"`
}

// OutputFact is one fact of a window's days. Label is which: weekday (the
// weekday that came to the most), week (the last seven days against the
// seven before, from the fourteenth day of a window) or biggest (the
// biggest day). Words is the line its module gives it.
type OutputFact struct {
	Label string `json:"label" enum:"weekday,week,biggest" tstype:"'weekday' | 'week' | 'biggest'"`
	Words string `json:"words" minLength:"1"`
}

// OutputMonth is one month of OutputAnswer.Months.
type OutputMonth struct {
	// Month is the month's first day, as YYYY-MM-DD.
	Month      string `json:"month" format:"date"`
	ValueMilli int64  `json:"valueMilli"`
}

// OutputDay is one day of a window asked by day. A total that adds amounts
// gives the day's sum; one that counts days gives 1000 (one) for a day with
// any reading and 0 for a day with none.
type OutputDay struct {
	// On is the day, as YYYY-MM-DD.
	On         string `json:"on" format:"date"`
	ValueMilli int64  `json:"valueMilli"`
}

// OutputStatus is how a number is going, as its module says it.
type OutputStatus struct {
	Tone  string `json:"tone" enum:"quiet,calm,good,attention,alert" tstype:"'quiet' | 'calm' | 'good' | 'attention' | 'alert'"`
	Words string `json:"words"`
}

// OutputReaders is the answer of GET /outputs/readers: who may read one
// ask, by the rule GET /outputs/read answers by.
type OutputReaders struct {
	// PersonIDs are the active people who may read it, in the family's order.
	PersonIDs []int64 `json:"personIds"`
	// Wall is whether a wall with nobody signed in may read it.
	Wall bool `json:"wall"`
}
