package wire

// GoalNew is what making a goal says. The type decides the shape, the unit
// and what is counted; the rest is the parent's.
type GoalNew struct {
	// ContainerID is the container the goal sits in.
	ContainerID int64  `json:"containerId" minimum:"1"`
	Title       string `json:"title" minLength:"1" maxLength:"80"`
	ShortTitle  string `json:"shortTitle,omitempty" maxLength:"24"`
	// LogLabel is the words on the Log button; left out for Log.
	LogLabel string `json:"logLabel,omitempty" maxLength:"24"`
	// IsUnderPlus lists the goal under the + on the screen.
	IsUnderPlus bool `json:"isUnderPlus,omitempty"`
	// TypeKey is a key from GET /goal-types.
	TypeKey string `json:"typeKey" minLength:"2" maxLength:"63"`
	Frame   string `json:"frame" enum:"by_date,year,repeating,open" tstype:"'by_date' | 'year' | 'repeating' | 'open'"`
	// Rhythm is what it is paced by; left out for a date. Left out otherwise,
	// the type's suggestion is used.
	Rhythm string `json:"rhythm,omitempty" enum:"each,day,week,month,quarter,year,whole" tstype:"'each' | 'day' | 'week' | 'month' | 'quarter' | 'year' | 'whole'"`
	// Period is what a repeating target is over; given only when repeating.
	Period string `json:"period,omitempty" enum:"day,week,month,year" tstype:"'day' | 'week' | 'month' | 'year'"`
	// Weekdays is a bit mask, Monday 1 to Sunday 64; left out for any day.
	Weekdays int `json:"weekdays,omitempty" minimum:"0" maximum:"127"`
	// StartMilli is where a reading begins; left out when it has no start.
	StartMilli  *int64 `json:"startMilli,omitempty"`
	TargetMilli *int64 `json:"targetMilli,omitempty"`
	FloorMilli  *int64 `json:"floorMilli,omitempty"`
	// UnitKind, UnitLabel and Decimals are taken only where the type lets a
	// parent choose them.
	UnitKind  string `json:"unitKind,omitempty" enum:"count,distance,weight,duration,money,percent" tstype:"'count' | 'distance' | 'weight' | 'duration' | 'money' | 'percent'"`
	UnitLabel string `json:"unitLabel,omitempty" maxLength:"16"`
	Decimals  *int   `json:"decimals,omitempty" minimum:"0" maximum:"2"`
	StartOn   string `json:"startOn" format:"date"`
	// DueOn is the end day. A year goal left without one ends on 31 December.
	DueOn    string `json:"dueOn,omitempty" format:"date"`
	Audience string `json:"audience" enum:"people,household" tstype:"'people' | 'household'"`
	Tracking string `json:"tracking" enum:"shared,each" tstype:"'shared' | 'each'"`
	// OwnerIDs is whose goal it is; empty for the household.
	OwnerIDs   []int64 `json:"ownerIds" nullable:"false" maxItems:"20"`
	SupportIDs []int64 `json:"supportIds,omitempty" maxItems:"20" uniqueItems:"true"`
	Why        string  `json:"why,omitempty" maxLength:"300"`
	// Steps are a list's steps, in order; given only for a list.
	Steps []GoalStepNew `json:"steps,omitempty" maxItems:"100"`
	// Picked is what was picked for each field of an offered type, at most
	// 4 KiB as JSON; given only for an offered type.
	Picked GoalPicked `json:"picked,omitempty"`
}

// GoalStepNew is one step of a new list.
type GoalStepNew struct {
	Title string `json:"title" minLength:"1" maxLength:"120"`
	// WeekOf is the Monday of the week the step belongs to.
	WeekOf string `json:"weekOf,omitempty" format:"date"`
	DueOn  string `json:"dueOn,omitempty" format:"date"`
	// IsGate is a step only a parent ticks.
	IsGate bool `json:"isGate"`
}

// GoalChange is what changing a goal says: every field is left out to leave
// it as it is. State and Outcome close a goal, or open a closed one again.
type GoalChange struct {
	Title      *string `json:"title,omitempty" minLength:"1" maxLength:"80"`
	ShortTitle *string `json:"shortTitle,omitempty" maxLength:"24"`
	// LogLabel sets the words on the Log button; empty goes back to Log.
	LogLabel *string `json:"logLabel,omitempty" maxLength:"24"`
	// IsUnderPlus lists the goal under the + on the screen, or not.
	IsUnderPlus *bool   `json:"isUnderPlus,omitempty"`
	Why         *string `json:"why,omitempty" maxLength:"300"`
	ContainerID *int64  `json:"containerId,omitempty" minimum:"1"`
	Rhythm      *string `json:"rhythm,omitempty" enum:"each,day,week,month,quarter,year,whole" tstype:"'each' | 'day' | 'week' | 'month' | 'quarter' | 'year' | 'whole'"`
	// TargetMilli and FloorMilli change the target of every number the goal
	// has now.
	TargetMilli *int64  `json:"targetMilli,omitempty"`
	FloorMilli  *int64  `json:"floorMilli,omitempty"`
	DueOn       *string `json:"dueOn,omitempty" format:"date"`
	// OwnerIDs and SupportIDs, when sent, are the whole list for that role:
	// who is left off stays in the history, and their entries keep their name.
	// A goal for people keeps at least one owner; a household goal has none.
	OwnerIDs   []int64 `json:"ownerIds,omitempty" maxItems:"20" uniqueItems:"true"`
	SupportIDs []int64 `json:"supportIds,omitempty" maxItems:"20" uniqueItems:"true"`
	// State closed needs an Outcome, and ends a parent's pause. State paused
	// pauses an open goal; state active resumes a paused goal, or opens a
	// closed one again.
	State   *string `json:"state,omitempty" enum:"active,paused,closed" tstype:"'active' | 'paused' | 'closed'"`
	Outcome *string `json:"outcome,omitempty" enum:"reached,missed,dropped" tstype:"'reached' | 'missed' | 'dropped'"`
	// Picked, for a goal that follows another module, is the whole new pick:
	// it is checked as when the goal was made, and read at once. It is how a
	// goal whose pick is gone (state missing) is pointed at something else.
	// The new pick feeds from the day it is sent: what the old one fed before
	// that day stays, and on that day the new pick owns the day.
	Picked GoalPicked `json:"picked,omitempty"`
	// Hand beside keeps logging by hand on a goal that follows another module,
	// whose offer says the module is the only place the number is kept. It
	// cannot be put back.
	Hand *string `json:"hand,omitempty" enum:"beside" tstype:"'beside'"`
	// IsStreakKept is asked only with a Rhythm that changes how often; on any
	// other change it is refused. Left out, the streak is left alone. False
	// starts the streak again: it counts from today, and what was hit before
	// still reads back in the record. True keeps it, as it was.
	IsStreakKept *bool `json:"isStreakKept,omitempty"`
	// ToHand true logs a goal whose number is no longer offered by hand from
	// now on: its source ends today and it becomes the plain type of its
	// shape, keeping every entry. Only while can.canSwitchToHand; refused
	// with any other field.
	ToHand bool `json:"toHand,omitempty"`
}

// GoalStepSet is a step ticked or put back.
type GoalStepSet struct {
	IsDone bool `json:"isDone"`
}
