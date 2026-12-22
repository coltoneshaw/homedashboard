package wire

import "encoding/json"

// What phase 5 writes, and the read types its routes first answer with
// (docs/goals/architecture/07-backend-and-api.md, sections 10.1 and 10.2).
// An input names only what a person chooses: ids of other things are the
// server's to check, and a value is whole thousandths in a field ending
// Milli. Nothing here lists a module's type, and no field exists for one.

// GoalSeenBy is who sees a goal or a container the day it is made.
type GoalSeenBy struct {
	// Audience is everyone (the bare wall too), parents, or the people named.
	Audience string `json:"audience" enum:"everyone,parents,people" tstype:"'everyone' | 'parents' | 'people'"`
	// PersonIDs are the people named; only for people.
	PersonIDs []int64 `json:"personIds,omitempty" maxItems:"20"`
}

// GoalPersonInput puts a person on a goal.
type GoalPersonInput struct {
	PersonID int64  `json:"personId" minimum:"1"`
	Role     string `json:"role" enum:"owner,support" tstype:"'owner' | 'support'"`
	// Note is a line about their part, at most 120 characters.
	Note string `json:"note,omitempty" maxLength:"120"`
}

// GoalTargetInput is the numbers of one track: a person's, or the goal's one
// shared or household number when PersonID is left out.
type GoalTargetInput struct {
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
	// StartMilli is where a reading starts; a measure only.
	StartMilli *int64 `json:"startMilli,omitempty"`
	// TargetMilli is the number to reach; left out for a goal with none.
	TargetMilli *int64 `json:"targetMilli,omitempty"`
	// FloorMilli is the line a reading must not pass; a measure only.
	FloorMilli *int64 `json:"floorMilli,omitempty"`
}

// GoalStepInput is one step of a list.
type GoalStepInput struct {
	// ID is the step being kept, on a change; left out for a new step.
	ID     *int64  `json:"id,omitempty" minimum:"1"`
	Title  string  `json:"title" minLength:"1" maxLength:"120"`
	WeekOf *string `json:"weekOf,omitempty" format:"date"`
	DueOn  *string `json:"dueOn,omitempty" format:"date"`
	// IsGate is a step only a parent ticks.
	IsGate bool `json:"isGate,omitempty"`
}

// GoalInput is a goal as it is made or changed. A change sends the whole
// definition again, with a reason and the day it takes effect.
type GoalInput struct {
	// ContainerID is where it goes; left out, the family's one container.
	ContainerID *int64 `json:"containerId,omitempty" minimum:"1"`
	Title       string `json:"title" minLength:"1" maxLength:"80"`
	ShortTitle  string `json:"shortTitle,omitempty" maxLength:"24"`
	Why         string `json:"why,omitempty" maxLength:"300"`
	// TypeKey is a built-in type: count, habit, measure, checklist, countdown.
	TypeKey string `json:"typeKey" pattern:"^[a-z][a-z0-9_]{1,30}(\\.[a-z][a-z0-9_]{1,30})?$"`
	// Aggregate is read only where the type leaves it to the parent; a
	// change of it needs a replacement.
	Aggregate string `json:"aggregate,omitempty" enum:"latest,best" tstype:"'latest' | 'best'"`
	// IsStepsOrdered is read only where the type leaves it to the parent.
	IsStepsOrdered bool `json:"isStepsOrdered,omitempty"`
	// Unit is read only for the parts the type leaves to the parent.
	Unit     *GoalUnit         `json:"unit,omitempty"`
	Frame    string            `json:"frame" enum:"by_date,year,repeating,open" tstype:"'by_date' | 'year' | 'repeating' | 'open'"`
	StartOn  string            `json:"startOn" format:"date"`
	DueOn    *string           `json:"dueOn,omitempty" format:"date"`
	Period   string            `json:"period,omitempty" enum:"day,week,month,year" tstype:"'day' | 'week' | 'month' | 'year'"`
	Weekdays int               `json:"weekdays,omitempty" minimum:"0" maximum:"127"`
	Rhythm   string            `json:"rhythm,omitempty" enum:"each,day,week,month,quarter,year,whole" tstype:"'each' | 'day' | 'week' | 'month' | 'quarter' | 'year' | 'whole'"`
	Audience string            `json:"audience" enum:"people,household" tstype:"'people' | 'household'"`
	Tracking string            `json:"tracking" enum:"shared,each" tstype:"'shared' | 'each'"`
	People   []GoalPersonInput `json:"people,omitempty" maxItems:"20"`
	// Targets is one entry for each track the goal has.
	Targets []GoalTargetInput `json:"targets,omitempty" maxItems:"20"`
	Steps   []GoalStepInput   `json:"steps,omitempty" maxItems:"100"`
	// IsCatchUp defaults to off; it is accepted only for an amount.
	IsCatchUp bool `json:"isCatchUp,omitempty"`

	// Reason is why a goal was changed; read on a change only.
	Reason string `json:"reason,omitempty" maxLength:"300"`
	// EffectiveOn is the day a change takes effect; read on a change only.
	EffectiveOn *string `json:"effectiveOn,omitempty" format:"date"`
	// IsStreakKept keeps the streak through a change that would restart it;
	// read on a change only.
	IsStreakKept bool `json:"isStreakKept,omitempty"`
	// IsSeenByMoreAccepted says yes to a move that shows the goal to more
	// people; read on a change only.
	IsSeenByMoreAccepted bool `json:"isSeenByMoreAccepted,omitempty"`
	// UnownedEntries is what becomes of entries that belong to nobody once a
	// shared number turns into one each: give them to a person or leave them
	// where they are. Read only on that change.
	UnownedEntries string `json:"unownedEntries,omitempty" enum:"give,leave" tstype:"'give' | 'leave'"`
	// UnownedToPersonID is who they go to; required with give, refused
	// otherwise, and a current owner.
	UnownedToPersonID *int64 `json:"unownedToPersonId,omitempty" minimum:"1"`
	// SeenBy is who sees it, written in the creating transaction; read on a
	// create only. Left out, the same as its container.
	SeenBy *GoalSeenBy `json:"seenBy,omitempty"`
}

// GoalEntryInput is one log, or the change of one.
type GoalEntryInput struct {
	// TrackID is the number it is on; left out for the goal's one live
	// track, or the person's on an each goal.
	TrackID *int64 `json:"trackId,omitempty" minimum:"1"`
	// StepID is the step it ticks; for a list only.
	StepID *int64 `json:"stepId,omitempty" minimum:"1"`
	// ValueMilli is the amount or reading; a tick and a step are 1000
	// whatever is sent.
	ValueMilli int64 `json:"valueMilli"`
	// On is the day; left out, today.
	On *string `json:"on,omitempty" format:"date"`
	// PersonID is whose it is, when someone logs for another.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
	Note     string `json:"note,omitempty" maxLength:"200"`
	// Detail is what the goal's type keeps beside the value, at most 1 KiB.
	Detail json.RawMessage `json:"detail,omitempty"`
	// Via is how it was logged: by hand, or at the weekly reset.
	Via string `json:"via,omitempty" enum:"hand,reset" tstype:"'hand' | 'reset'"`
}

// GoalOutcomeInput is how a goal is closed.
type GoalOutcomeInput struct {
	Outcome string `json:"outcome" enum:"reached,missed,dropped" tstype:"'reached' | 'missed' | 'dropped'"`
}

// GoalContainerInput is a container as it is made or changed.
type GoalContainerInput struct {
	Name      string  `json:"name" minLength:"1" maxLength:"60"`
	Note      string  `json:"note,omitempty" maxLength:"2000"`
	StartOn   *string `json:"startOn,omitempty" format:"date"`
	EndOn     *string `json:"endOn,omitempty" format:"date"`
	ParentID  *int64  `json:"parentId,omitempty" minimum:"1"`
	SortOrder *int    `json:"sortOrder,omitempty"`
	// IsSeenByMoreAccepted says yes to a move that shows the container to
	// more people.
	IsSeenByMoreAccepted bool `json:"isSeenByMoreAccepted,omitempty"`
	// Goals are made with the container, at most 20; on create only.
	Goals []GoalInput `json:"goals,omitempty" maxItems:"20"`
	// SeenBy is who sees it, written in the creating transaction; on create
	// only.
	SeenBy *GoalSeenBy `json:"seenBy,omitempty"`
}

// GoalPutAwayChoice is what becomes of one open goal inside a container
// being put away: it is closed with an outcome, or moved to another
// container.
type GoalPutAwayChoice struct {
	GoalID      int64  `json:"goalId" minimum:"1"`
	Outcome     string `json:"outcome,omitempty" enum:"reached,missed,dropped" tstype:"'reached' | 'missed' | 'dropped'"`
	ContainerID *int64 `json:"containerId,omitempty" minimum:"1"`
}

// GoalContainerPutAwayInput puts a container away.
type GoalContainerPutAwayInput struct {
	// Goals is a choice for every open goal inside. This phase accepts it
	// only empty.
	Goals []GoalPutAwayChoice `json:"goals" maxItems:"200"`
}

// GoalSkipInput skips one window of one goal.
type GoalSkipInput struct {
	GoalID int64 `json:"goalId" minimum:"1"`
	// PersonID is one owner of an each goal; left out, everyone on it.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
	// On is a day inside the window to skip; the server works out the window.
	On     string `json:"on" format:"date"`
	Reason string `json:"reason,omitempty" maxLength:"80"`
}

// GoalAwayInput sets time away.
type GoalAwayInput struct {
	// PersonID is who is away; left out, the household.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
	FromOn   string `json:"fromOn" format:"date"`
	ToOn     string `json:"toOn" format:"date"`
	Reason   string `json:"reason,omitempty" maxLength:"80"`
}

// GoalSkip is one window of one goal that is not time, or a gap Goals paused
// for a module that cannot answer for it.
type GoalSkip struct {
	ID     int64 `json:"id"`
	GoalID int64 `json:"goalId"`
	// PersonID is whose; left out, everyone on the goal.
	PersonID *int64 `json:"personId,omitempty"`
	FromOn   string `json:"fromOn" format:"date"`
	ToOn     string `json:"toOn" format:"date"`
	Kind     string `json:"kind" enum:"skip,paused" tstype:"'skip' | 'paused'"`
	Reason   string `json:"reason"`
	// CreatedByID is who made it; left out for a pause Goals made.
	CreatedByID *int64 `json:"createdById,omitempty"`
	CreatedAt   string `json:"createdAt" format:"date-time"`
}

// GoalSkipList is the skips of a goal, oldest first.
type GoalSkipList struct {
	Skips []GoalSkip `json:"skips"`
}

// GoalAway is a run of days a person, or the household, is away.
type GoalAway struct {
	ID int64 `json:"id"`
	// PersonID is who is away; left out, the household.
	PersonID    *int64 `json:"personId,omitempty"`
	FromOn      string `json:"fromOn" format:"date"`
	ToOn        string `json:"toOn" format:"date"`
	Reason      string `json:"reason"`
	CreatedByID *int64 `json:"createdById,omitempty"`
	CreatedAt   string `json:"createdAt" format:"date-time"`
}

// GoalAwayList is every run of time away, oldest first.
type GoalAwayList struct {
	Away []GoalAway `json:"away"`
}

// GoalRevision is one dated change to a goal: what a field said before the
// day and what it says from it. Only the pair for its field is sent. A move
// between containers, a change of type and a change of tracking are history
// the screen does not draw and are not sent.
type GoalRevision struct {
	ID int64 `json:"id"`
	// TrackID is the number that changed; left out for the goal's own fields.
	TrackID *int64 `json:"trackId,omitempty"`
	Field   string `json:"field" enum:"target_milli,start_milli,floor_milli,start_on,due_on,period,weekdays,frame,rhythm,is_catch_up" tstype:"'target_milli' | 'start_milli' | 'floor_milli' | 'start_on' | 'due_on' | 'period' | 'weekdays' | 'frame' | 'rhythm' | 'is_catch_up'"`
	// EffectiveOn is the day it took effect.
	EffectiveOn string `json:"effectiveOn" format:"date"`
	Reason      string `json:"reason"`
	// ByID is who changed it; left out when that person is gone.
	ByID *int64 `json:"byId,omitempty"`
	At   string `json:"at" format:"date-time"`

	OldMilli *int64  `json:"oldMilli,omitempty"`
	NewMilli *int64  `json:"newMilli,omitempty"`
	OldMask  *int    `json:"oldMask,omitempty" minimum:"1" maximum:"127"`
	NewMask  *int    `json:"newMask,omitempty" minimum:"1" maximum:"127"`
	OldDate  *string `json:"oldDate,omitempty" format:"date"`
	NewDate  *string `json:"newDate,omitempty" format:"date"`
	// OldText and NewText are a period, frame or rhythm, or on and off for
	// the catch-up switch.
	OldText *string `json:"oldText,omitempty"`
	NewText *string `json:"newText,omitempty"`
}

// GoalEntryEdit is one recorded change to a hand entry: who, when, and for a
// changed entry what it said before and after.
type GoalEntryEdit struct {
	At string `json:"at" format:"date-time"`
	// ByID is who made the change; left out for a supersede and for a
	// restore, which only a job writes.
	ByID *int64 `json:"byId,omitempty"`
	Kind string `json:"kind" enum:"changed,removed,restored,superseded" tstype:"'changed' | 'removed' | 'restored' | 'superseded'"`
	// The four pairs are set for changed and left out for the other kinds.
	OldOn         *string         `json:"oldOn,omitempty" format:"date"`
	NewOn         *string         `json:"newOn,omitempty" format:"date"`
	OldValueMilli *int64          `json:"oldValueMilli,omitempty"`
	NewValueMilli *int64          `json:"newValueMilli,omitempty"`
	OldNote       *string         `json:"oldNote,omitempty"`
	NewNote       *string         `json:"newNote,omitempty"`
	OldDetail     json.RawMessage `json:"oldDetail,omitempty"`
	NewDetail     json.RawMessage `json:"newDetail,omitempty"`
}

// GoalEntryEditList is an entry's record, oldest first.
type GoalEntryEditList struct {
	Edits []GoalEntryEdit `json:"edits"`
}

// GoalPaceChoice is one rhythm the form offers for keeping pace.
type GoalPaceChoice struct {
	Rhythm string `json:"rhythm" enum:"each,day,week,month,quarter,year,whole" tstype:"'each' | 'day' | 'week' | 'month' | 'quarter' | 'year' | 'whole'"`
	// ShareMilli is what would come due in each of its windows.
	ShareMilli int64 `json:"shareMilli"`
	// Sentence is the share in words: "2 books each month".
	Sentence string `json:"sentence"`
}

// GoalPaceOffer is what the form's "Keep pace by" shows for a goal as it is
// being stated.
type GoalPaceOffer struct {
	// IsAsked is true when the form puts the question at all.
	IsAsked bool             `json:"isAsked"`
	Rhythms []GoalPaceChoice `json:"rhythms"`
	// Chosen is the rhythm the form starts on; left out when there is none.
	Chosen string `json:"chosen,omitempty" enum:"each,day,week,month,quarter,year,whole" tstype:"'each' | 'day' | 'week' | 'month' | 'quarter' | 'year' | 'whole'"`
	// CanCatchUp is true when the goal as stated may show the catch-up
	// switch: its type allows it and an amount adds up in a week or a month.
	CanCatchUp bool `json:"canCatchUp"`
}
