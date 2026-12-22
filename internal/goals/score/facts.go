package score

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// Health is a track's status. The values are the wire's too.
type Health string

// The statuses.
const (
	OnTrack  Health = "on_track"
	Push     Health = "push"
	Behind   Health = "behind"
	Over     Health = "over" // a cap that went over
	NoHealth Health = "none" // nothing to say: not started, or a goal with no status
)

// Reason says why a status is what it is, for the words the service picks.
type Reason string

// The reasons.
const (
	ReasonNone       Reason = ""
	ReasonNotStarted Reason = "not_started"
	ReasonDone       Reason = "done"        // this period's is done; a repeating goal never finishes
	ReasonReached    Reason = "reached"     // the whole target is met
	ReasonOverdue    Reason = "overdue"     // past the end date with the target unmet
	ReasonBelowFloor Reason = "below_floor" // a level on the wrong side of its floor
	ReasonWrongWay   Reason = "wrong_way"   // a level on the wrong side of its start
	ReasonCapPassed  Reason = "cap_passed"  // the whole cap is gone
	ReasonMissedRun  Reason = "missed_run"  // windows missed in a row
)

// Outcome is how one finished window ended. The streak, the run of misses
// and catch-up treat LeftOut and Skipped alike; they are two words so the
// record can draw a skipped window with its own mark. A window that is both
// cut short and wholly skipped is Skipped.
type Outcome string

// The outcomes.
const (
	Hit      Outcome = "hit"
	Missed   Outcome = "missed"
	CaughtUp Outcome = "caught_up" // missed, and made up in the window after
	LeftOut  Outcome = "left_out"  // neither: cut short, with no item, or a target that came to zero
	Skipped  Outcome = "skipped"   // neither: every day of it was skipped
)

// Mark is one finished window and how it ended.
type Mark struct {
	From, To dates.Date
	Outcome  Outcome
}

// Running is the rhythm or window that holds the day asked about.
type Running struct {
	From, To dates.Date
	Done     quantity.Quantity
	Of       quantity.Quantity // this rhythm's ask in full; the allowance for a cap
	Left     quantity.Quantity // a cap only
	Met      bool
}

// Ask is the next thing to do and the day it is due.
type Ask struct {
	Amount quantity.Quantity
	By     dates.Date
	StepID int64 // steps only
}

// Streak is windows hit in a row, and the longest such run.
type Streak struct{ Count, Best int }

// CatchUp is what would make up the window just missed, for a goal whose
// catch-up switch is on.
type CatchUp struct {
	Short quantity.Quantity
	Need  quantity.Quantity
	By    dates.Date
}

// Facts is everything Score says about one track on one day. Fractions are
// whole parts per thousand, never floats.
type Facts struct {
	Family        Family
	Health        Health
	Reason        Reason
	HasTarget     bool
	Done          quantity.Quantity // in the window: the sum, the distance covered, steps done
	Of            quantity.Quantity // the window's target, or the distance for a level
	PerMille      int               // Done over Of, 0 to 1000
	Current       quantity.Quantity // level only
	HasDue        bool              // adds up only
	Due           quantity.Quantity
	DuePerMille   int
	Share         quantity.Quantity
	ShortPerMille int
	Running       *Running
	Ask           *Ask
	Streak        Streak
	Record        []Mark // newest twelve, oldest first
	MissedLast    bool
	CatchUp       *CatchUp
	LastOn        dates.Date // the newest entry on or before the day; else Track.BeforeLastOn
	ReachedTarget bool
	HasEnd        bool
	DaysLeft      int // DueOn minus the day asked about; negative when past
}

// DaysLeft is all there is to know about a date goal: the days from asOf to
// dueOn, negative once it has passed.
func DaysLeft(dueOn, asOf dates.Date) int { return dueOn.Sub(asOf) }
