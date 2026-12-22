package wire

// The goals a screen reads (docs/goals/architecture/07-backend-and-api.md,
// sections 10.1 and 10.3). A value is whole thousandths in an integer field
// whose name ends Milli; the screen formats it with the unit's decimals. A
// fraction is a number from 0 to 1. Every sentence is the server's: a screen
// shows it and never words a status itself. Whoever is sent a goal is sent
// all of it, so there is one form of each type and no switch for amounts;
// every sentence that holds an amount comes again in words that hold none.

// GoalUnit is what one value of a goal is.
type GoalUnit struct {
	Kind string `json:"kind" enum:"none,count,distance,weight,duration,money,percent" tstype:"'none' | 'count' | 'distance' | 'weight' | 'duration' | 'money' | 'percent'"`
	// Label is what follows a number: "mi", "books". Empty for none.
	Label string `json:"label"`
	// Decimals is how many places a value is shown with.
	Decimals int `json:"decimals" minimum:"0" maximum:"3"`
	// StepMilli is the smallest change a value takes.
	StepMilli int64 `json:"stepMilli" minimum:"1"`
}

// GoalPace is how a goal that adds up keeps pace: what each rhythm should
// hold and what has come due so far.
type GoalPace struct {
	// Text is the share in a sentence: "2 books each month".
	Text string `json:"text"`
	// TextInWords is the same sentence with no amount in it; it may be empty.
	TextInWords string `json:"textInWords"`
	// Short is the same, for a small tile.
	Short string `json:"short"`
	// ShareMilli is what one whole rhythm should hold.
	ShareMilli int64 `json:"shareMilli"`
	// DueMilli is what had come due by the end of the last finished rhythm.
	DueMilli int64 `json:"dueMilli"`
	// ShortBy is how many rhythms' worth the track is short of what has
	// come due; 0 when it is not short.
	ShortBy float64 `json:"shortBy" minimum:"0"`
}

// GoalRunning is the rhythm or window that holds today. It is shown and is
// never part of the status.
type GoalRunning struct {
	From      string `json:"from" format:"date"`
	To        string `json:"to" format:"date"`
	DoneMilli int64  `json:"doneMilli"`
	// OfMilli is what it is to hold; left out when the goal has no target.
	OfMilli *int64 `json:"ofMilli,omitempty"`
	// LeftMilli is what a cap may still take; left out unless a cap.
	LeftMilli *int64 `json:"leftMilli,omitempty"`
	IsMet     bool   `json:"isMet"`
	// Fraction is done over what it is to hold, held at 1; left out when
	// the goal has no target.
	Fraction *float64 `json:"fraction,omitempty" minimum:"0" maximum:"1"`
	// Label is "12 of 20 books this month".
	Label string `json:"label"`
	// LabelInWords is the same sentence with no amount in it; it may be
	// empty.
	LabelInWords string `json:"labelInWords"`
}

// GoalStreak is windows hit in a row, in the goal's own window.
type GoalStreak struct {
	Count int `json:"count" minimum:"0"`
	Best  int `json:"best" minimum:"0"`
	// Label is the count in the goal's window: "5 wk", "12 days".
	Label string `json:"label"`
}

// GoalMark is one finished window and how it ended.
type GoalMark struct {
	From string `json:"from" format:"date"`
	To   string `json:"to" format:"date"`
	// Outcome is hit, missed, caught up (missed and made up in the window
	// after), left out (cut short) or skipped (every day of it skipped).
	Outcome string `json:"outcome" enum:"hit,missed,caught_up,left_out,skipped" tstype:"'hit' | 'missed' | 'caught_up' | 'left_out' | 'skipped'"`
	// Label is the window in words: "28 Jun to 4 Jul". It holds no amount.
	Label string `json:"label"`
}

// GoalCatchUp is what would make up the window just missed, for a goal
// whose catch-up switch is on.
type GoalCatchUp struct {
	ShortMilli int64  `json:"shortMilli"`
	NeedMilli  int64  `json:"needMilli"`
	By         string `json:"by" format:"date"`
}

// GoalRecord is a track's finished windows, oldest first.
type GoalRecord struct {
	// Marks are the newest twelve on a list, the newest 53 on one goal.
	Marks []GoalMark `json:"marks"`
	// NewWindowLabel is "A new week" after a miss, or "Caught up"; left out
	// otherwise.
	NewWindowLabel string `json:"newWindowLabel,omitempty"`
	// CatchUp is left out unless the window just missed can still be made
	// up.
	CatchUp *GoalCatchUp `json:"catchUp,omitempty"`
}

// GoalAsk is the next thing to do on a track and the day it is due.
type GoalAsk struct {
	// Text is "Add 10 books by Sun 20 Dec".
	Text string `json:"text"`
	// TextInWords is the same sentence with no amount in it; it may be
	// empty.
	TextInWords string `json:"textInWords"`
	Short       string `json:"short"`
	// AmountMilli is what to add; left out when the ask is a step.
	AmountMilli *int64 `json:"amountMilli,omitempty"`
	By          string `json:"by" format:"date"`
	// StepID is the step to tick; left out unless the ask is a step.
	StepID *int64 `json:"stepId,omitempty"`
	// IsTickable is true when one tick meets or advances it, so the tile's
	// control reads "Tick" and not an amount.
	IsTickable bool `json:"isTickable"`
	// TodoID is the to-do this ask is on the list as; left out until goals
	// send to-dos.
	TodoID string `json:"todoId,omitempty"`
}

// GoalCell is one thing a tile can tick: a day of the running window, or a
// step of a list.
type GoalCell struct {
	// On is the day; left out for a step's cell.
	On string `json:"on,omitempty" format:"date"`
	// StepID is the step; left out for a day's cell.
	StepID *int64 `json:"stepId,omitempty"`
	// State is done (it has an entry), open (it can still be ticked), past
	// (an earlier day with nothing) or off (a day the goal does not ask for).
	State string `json:"state" enum:"done,open,past,off" tstype:"'done' | 'open' | 'past' | 'off'"`
	// Label is the weekday's short name or the step's title.
	Label string `json:"label"`
	// EntryID is the entry that ticked it; left out when none did.
	EntryID *int64 `json:"entryId,omitempty"`
}

// GoalPoint is one day of a track's history, for a trend.
type GoalPoint struct {
	On string `json:"on" format:"date"`
	// ValueMilli is, for a total, everything counted in its window up to
	// and including the day; for a level, the reading that day.
	ValueMilli int64 `json:"valueMilli"`
	// Fraction is the value against the target; left out with no target.
	Fraction *float64 `json:"fraction,omitempty" minimum:"0" maximum:"1"`
	// DueMilli is what had come due by the day; left out with no pace.
	DueMilli *int64 `json:"dueMilli,omitempty"`
}

// GoalAmounts are a track's numbers as they stand.
type GoalAmounts struct {
	// StartMilli is where a level started; left out with none.
	StartMilli *int64 `json:"startMilli,omitempty"`
	// CurrentMilli is what a total holds, or a level's reading.
	CurrentMilli int64 `json:"currentMilli"`
	// TargetMilli is left out with no target.
	TargetMilli *int64 `json:"targetMilli,omitempty"`
	// FloorMilli is left out with no floor.
	FloorMilli *int64 `json:"floorMilli,omitempty"`
	// RemainingMilli is the target less what is done, never below zero; for
	// a cap, what may still be taken. Left out with no target.
	RemainingMilli *int64 `json:"remainingMilli,omitempty"`
}

// GoalTrackCan is what may be done with one track.
type GoalTrackCan struct {
	// CanLog is true when the person signed in on this request may log it.
	CanLog bool `json:"canLog"`
	// LogPersonIDs are who may log it as themselves, in family order. It
	// does not depend on who is asking; the server decides again on a write.
	LogPersonIDs []int64 `json:"logPersonIds"`
}

// GoalTrack is one scored number of a goal: a person's, or the goal's shared
// or household one.
type GoalTrack struct {
	TrackID int64 `json:"trackId"`
	// PersonID is left out for the shared or household number.
	PersonID *int64 `json:"personId,omitempty"`
	// Fraction is how far along it is; left out with no target.
	Fraction *float64 `json:"fraction,omitempty" minimum:"0" maximum:"1"`
	// DueFraction is how far along it should be; left out with no pace.
	DueFraction *float64     `json:"dueFraction,omitempty" minimum:"0" maximum:"1"`
	Pace        *GoalPace    `json:"pace,omitempty"`
	Running     *GoalRunning `json:"running,omitempty"`
	// Health is the status: on track, needs a push, behind, over a cap, or
	// nothing to say.
	Health string `json:"health" enum:"on_track,push,behind,over,none" tstype:"'on_track' | 'push' | 'behind' | 'over' | 'none'"`
	// HealthLabel is the chip's words, empty when there is no chip.
	HealthLabel string `json:"healthLabel"`
	// Tone is what the chip means: quiet when there is none.
	Tone string `json:"tone" enum:"quiet,calm,good,attention,alert" tstype:"'quiet' | 'calm' | 'good' | 'attention' | 'alert'"`
	// Standing is where it stands in a sentence: "4 of 12 books".
	Standing string `json:"standing"`
	// StandingInWords is the same sentence with no amount in it; it may be
	// empty.
	StandingInWords  string       `json:"standingInWords"`
	HasReachedTarget bool         `json:"hasReachedTarget"`
	Streak           *GoalStreak  `json:"streak,omitempty"`
	Record           *GoalRecord  `json:"record,omitempty"`
	LastOn           *string      `json:"lastOn,omitempty" format:"date"`
	LastLabel        string       `json:"lastLabel,omitempty"`
	Ask              *GoalAsk     `json:"ask,omitempty"`
	Cells            []GoalCell   `json:"cells"`
	Series           []GoalPoint  `json:"series"`
	Amounts          *GoalAmounts `json:"amounts,omitempty"`
	Can              GoalTrackCan `json:"can"`
	// Year is the track's last 52 weeks as day or week marks. Only
	// get-goal-series with span=year sets it, and only for a goal judged by
	// the day or the week.
	Year *GoalYear `json:"year,omitempty"`
}

// GoalYearWindow is one cell of the year grid: a day for an every-day goal,
// a week (Monday to Sunday) for a weekly one.
type GoalYearWindow struct {
	// From is the window's first day; To its last.
	From string `json:"from" format:"date"`
	To   string `json:"to" format:"date"`
	// Mark is done, missed, streakEnded (the miss that ended a streak),
	// skipped (a skip covers the whole window), away (time away covers it)
	// or notYet (before the goal's start, after today, today's window while
	// it is not done yet, or a day the goal did not ask for).
	Mark string `json:"mark" enum:"done,missed,streakEnded,skipped,away,notYet" tstype:"'done' | 'missed' | 'streakEnded' | 'skipped' | 'away' | 'notYet'"`
	// InStreak is true for the windows of the streak running now: from its
	// first done window to its last, skipped and away ones between included.
	InStreak bool `json:"inStreak"`
	// IsToday is true for the window that holds today.
	IsToday bool `json:"isToday"`
}

// GoalLostStreak is the newest streak that ended, when none is running.
type GoalLostStreak struct {
	Length int    `json:"length" minimum:"1"`
	Unit   string `json:"unit" enum:"day,week" tstype:"'day' | 'week'"`
	// EndedOn is the first day of the window that was missed.
	EndedOn string `json:"endedOn" format:"date"`
}

// GoalYear is one track's last 52 weeks, scored by the server.
type GoalYear struct {
	Unit string `json:"unit" enum:"day,week" tstype:"'day' | 'week'"`
	// Windows are oldest first: 52 weeks, or the 364 days of them.
	Windows []GoalYearWindow `json:"windows"`
	// StreakNow is the streak running today and Best the longest there has
	// been, in windows.
	StreakNow int `json:"streakNow" minimum:"0"`
	Best      int `json:"best" minimum:"0"`
	// MissedCount is the missed windows (streakEnded included) among
	// Windows.
	MissedCount int `json:"missedCount" minimum:"0"`
	// LastLost is left out while a streak is running or none ever ended.
	LastLost *GoalLostStreak `json:"lastLost,omitempty"`
}

// GoalCan is what the reader may do with a goal.
type GoalCan struct {
	CanManage bool `json:"canManage"`
	// CanLogByHand is false when the goal's type takes no hand entry, or
	// the goal is closed.
	CanLogByHand bool `json:"canLogByHand"`
}

// GoalContainerRef names one container on a goal's or a container's path.
type GoalContainerRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Goal is one goal as its reader may see it, scored for today.
type Goal struct {
	ID int64 `json:"id"`
	// SeriesID is the first goal of the run of goals this one repeats or
	// replaced: what a tile is keyed by, and the goal's thing in Admin,
	// Visibility.
	SeriesID    int64 `json:"seriesId"`
	ContainerID int64 `json:"containerId"`
	// ContainerPath is the containers from the top down to the goal's own,
	// starting below the nearest one the reader may not see.
	ContainerPath     []GoalContainerRef `json:"containerPath"`
	ContinuesGoalID   *int64             `json:"continuesGoalId,omitempty"`
	ContinuesKind     string             `json:"continuesKind,omitempty" enum:"repeat,replacement" tstype:"'repeat' | 'replacement'"`
	ContinuedByGoalID *int64             `json:"continuedByGoalId,omitempty"`
	Title             string             `json:"title"`
	ShortTitle        string             `json:"shortTitle"`
	// TypeKey is the goal's type: a built-in such as "count", or a module's
	// offer.
	TypeKey string `json:"typeKey"`
	Shape   string `json:"shape" enum:"total,level,steps,date" tstype:"'total' | 'level' | 'steps' | 'date'"`
	Frame   string `json:"frame" enum:"by_date,year,repeating,open" tstype:"'by_date' | 'year' | 'repeating' | 'open'"`
	// Rhythm is what it is paced by; left out for a date.
	Rhythm string `json:"rhythm,omitempty" enum:"each,day,week,month,quarter,year,whole" tstype:"'each' | 'day' | 'week' | 'month' | 'quarter' | 'year' | 'whole'"`
	// Period is what a repeating target is over; left out otherwise.
	Period string `json:"period,omitempty" enum:"day,week,month,year" tstype:"'day' | 'week' | 'month' | 'year'"`
	// Weekdays is the days a habit on fixed days asks for, as a bit mask:
	// Monday 1, Tuesday 2 and so on to Sunday 64. Left out for any day.
	Weekdays       int      `json:"weekdays,omitempty" minimum:"0" maximum:"127"`
	Aggregate      string   `json:"aggregate,omitempty" enum:"latest,best" tstype:"'latest' | 'best'"`
	IsStepsOrdered bool     `json:"isStepsOrdered"`
	Unit           GoalUnit `json:"unit"`
	// Audience is people (named people own it) or household (it is
	// everyone's, and an entry credits nobody).
	Audience string `json:"audience" enum:"people,household" tstype:"'people' | 'household'"`
	// Tracking is shared (one number) or each (one per owner).
	Tracking   string  `json:"tracking" enum:"shared,each" tstype:"'shared' | 'each'"`
	OwnerIDs   []int64 `json:"ownerIds"`
	SupportIDs []int64 `json:"supportIds"`
	// State is active, done (every number reached, not yet closed) or
	// closed. An archived goal keeps the state it had.
	State   string `json:"state" enum:"active,done,closed" tstype:"'active' | 'done' | 'closed'"`
	Outcome string `json:"outcome,omitempty" enum:"reached,missed,dropped,replaced" tstype:"'reached' | 'missed' | 'dropped' | 'replaced'"`
	// ArchivedAt is set for a goal made by mistake that shows nowhere.
	ArchivedAt *string `json:"archivedAt,omitempty" format:"date-time"`
	StartOn    string  `json:"startOn" format:"date"`
	DueOn      *string `json:"dueOn,omitempty" format:"date"`
	// DaysLeft is from today to the end date, negative once it has passed;
	// left out with no end date.
	DaysLeft  *int        `json:"daysLeft,omitempty"`
	IsCatchUp bool        `json:"isCatchUp"`
	Tracks    []GoalTrack `json:"tracks"`
	// Drawings are the ways a tile may draw it, the default first.
	Drawings []string `json:"drawings"`
	Can      GoalCan  `json:"can"`
}

// GoalStep is one step of a list.
type GoalStep struct {
	ID        int64   `json:"id"`
	Title     string  `json:"title"`
	SortOrder int     `json:"sortOrder"`
	WeekOf    *string `json:"weekOf,omitempty" format:"date"`
	DueOn     *string `json:"dueOn,omitempty" format:"date"`
	// IsGate is a step only a parent ticks; it is left out of the count.
	IsGate bool `json:"isGate"`
	IsDone bool `json:"isDone"`
}

// GoalPerson is someone on a goal: an owner, whose goal it is, or a
// supporter, who backs it.
type GoalPerson struct {
	PersonID int64  `json:"personId"`
	Role     string `json:"role" enum:"owner,support" tstype:"'owner' | 'support'"`
	Note     string `json:"note"`
	// LeftOn is the day they came off the goal; left out while they are on
	// it.
	LeftOn *string `json:"leftOn,omitempty" format:"date"`
}

// GoalNeighbour is the goal just before or just after one in its series.
type GoalNeighbour struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	// Kind is how the later of the two continues the earlier.
	Kind string `json:"kind" enum:"repeat,replacement" tstype:"'repeat' | 'replacement'"`
}

// GoalDetail is one goal with everything about it: the answer of GET
// /goals/{id} and GET /goal-series/{id}.
type GoalDetail struct {
	Goal   `tstype:",extends"`
	Why    string       `json:"why"`
	Steps  []GoalStep   `json:"steps"`
	People []GoalPerson `json:"people"`
	// Revisions are its dated changes, in the order they take effect.
	Revisions []GoalRevision `json:"revisions"`
	// Skips are the windows a parent skipped, oldest first.
	Skips []GoalSkip `json:"skips"`
	// SeenBy is who sees it, worked out for the bare wall and for each kid;
	// sent only to a reader who may manage the goal.
	SeenBy *GoalSeenBy `json:"seenBy,omitempty"`
	// Before is the goal this one repeats or replaced; left out for the
	// first of a series.
	Before *GoalNeighbour `json:"before,omitempty"`
	// After is the goal that repeats or replaced this one; left out for the
	// newest.
	After *GoalNeighbour `json:"after,omitempty"`
}

// GoalList is the answer of GET /goals.
type GoalList struct {
	Goals []Goal `json:"goals"`
	// Rollup counts the tracks of the goals in the answer.
	Rollup GoalRollup `json:"rollup"`
	// IsMoreForParents is true when a goal the request asked about was left
	// out for this reader. It is one bit: no count and no name.
	IsMoreForParents bool `json:"isMoreForParents"`
}

// GoalType is one type of goal the new-goal form offers.
type GoalType struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Blurb string `json:"blurb"`
	Shape string `json:"shape" enum:"total,level,steps,date" tstype:"'total' | 'level' | 'steps' | 'date'"`
	// Direction is the one the type pins; left out when the form asks.
	Direction string `json:"direction,omitempty" enum:"at_least,at_most" tstype:"'at_least' | 'at_most'"`
	// Aggregate is the one the type pins; left out when the form asks.
	Aggregate string   `json:"aggregate,omitempty" enum:"latest,best" tstype:"'latest' | 'best'"`
	Unit      GoalUnit `json:"unit"`
	Frames    []string `json:"frames"`
	// Periods are offered when the frame repeats.
	Periods []string `json:"periods"`
	// Rhythms are every rhythm a goal of the type can be paced by.
	Rhythms []string `json:"rhythms"`
	// QuickAddsMilli are the amounts a tile's one-tap control adds.
	QuickAddsMilli []int64 `json:"quickAddsMilli"`
	// Drawings are the ways a tile may draw it, the default first.
	Drawings []string `json:"drawings"`
	// CanCatchUp is true when a goal of the type may have its catch-up
	// switch on.
	CanCatchUp bool `json:"canCatchUp"`
}

// GoalTypeList is the answer of GET /goal-types.
type GoalTypeList struct {
	Types []GoalType `json:"types"`
}
