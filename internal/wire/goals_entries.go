package wire

import "encoding/json"

// GoalEntry is one dated fact on a track: an amount, a reading or a tick.
type GoalEntry struct {
	ID      int64 `json:"id"`
	TrackID int64 `json:"trackId"`
	// StepID is the step it ticked; left out unless it ticked one.
	StepID     *int64 `json:"stepId,omitempty"`
	On         string `json:"on" format:"date"`
	ValueMilli int64  `json:"valueMilli"`
	// Amount is what a money goal's entry was, "$62", for a reader who may
	// see its amounts (a parent). Left out on every other goal and for every
	// other reader.
	Amount string `json:"amount,omitempty"`
	// PersonID is who it is for; left out on a household goal, whose
	// entries credit nobody.
	PersonID *int64 `json:"personId,omitempty"`
	Note     string `json:"note"`
	// Detail is what the goal's type keeps beside the value: reps, minutes.
	Detail json.RawMessage `json:"detail"`
	// Origin is where it was logged: by hand, from the to-do list, at the
	// weekly reset, or copied from the module the goal follows.
	Origin string `json:"origin" enum:"hand,todo,reset,source" tstype:"'hand' | 'todo' | 'reset' | 'source'"`
	// IsSuperseded is true for an entry logged by hand that an entry from
	// the module took the place of. It is voided too.
	IsSuperseded bool `json:"isSuperseded,omitempty"`
	// IsPossibleDuplicate is true for a live entry logged by hand on a day
	// the module already gave an entry for, on the same number.
	IsPossibleDuplicate bool `json:"isPossibleDuplicate,omitempty"`
	// IsVoided is true for an entry that was removed. It is listed, and not
	// counted.
	IsVoided bool `json:"isVoided"`
	// CanVoid is true when the reader may take this entry back: the void
	// route would take it. False for one already voided, one another
	// screen keeps, and one the reader could not log.
	CanVoid bool `json:"canVoid"`
	// VoidedByID is who took it back; left out unless the entry is voided
	// and a person did it (an older entry, a token or the wall has none).
	VoidedByID *int64 `json:"voidedById,omitempty"`
	// EnteredAt is when it was logged. On is the day it counts for; this is
	// the moment it was typed in.
	EnteredAt string `json:"enteredAt" format:"date-time"`
	// EnteredByID is set only when the entry is for one parent and the other
	// parent entered it. Who entered an entry is otherwise not sent.
	EnteredByID *int64 `json:"enteredById,omitempty"`
	// GoalID and GoalTitle say whose entry it is on a list across goals;
	// left out on one goal's list.
	GoalID    *int64 `json:"goalId,omitempty"`
	GoalTitle string `json:"goalTitle,omitempty"`
}

// GoalEntryLog is what logging an entry on a goal says. Left out, On is
// today, and PersonID is the track's person, or the person signed in.
type GoalEntryLog struct {
	// TrackID is the number it is for.
	TrackID int64 `json:"trackId" minimum:"1"`
	// On is the day it counts for, not after today.
	On string `json:"on,omitempty" format:"date"`
	// ValueMilli is the amount, the reading, or 1000 for a tick.
	ValueMilli int64 `json:"valueMilli"`
	// StepID is the step ticked, on a list; the value is then 1000.
	StepID *int64 `json:"stepId,omitempty" minimum:"1"`
	// PersonID is who did it, on a shared number several people may log.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
	Note     string `json:"note,omitempty" maxLength:"200"`
}

// GoalEntryList is a list of entries, newest first.
type GoalEntryList struct {
	Entries []GoalEntry `json:"entries"`
	// IsMoreForParents is true when a goal the request reached was left out
	// for this reader; always false on one goal's list.
	IsMoreForParents bool `json:"isMoreForParents"`
}
