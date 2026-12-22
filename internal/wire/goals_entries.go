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
	// PersonID is who it is for; left out on a household goal, whose
	// entries credit nobody.
	PersonID *int64 `json:"personId,omitempty"`
	Note     string `json:"note"`
	// Detail is what the goal's type keeps beside the value: reps, minutes.
	Detail json.RawMessage `json:"detail"`
	// Origin is where it was logged: by hand, from the to-do list, or at the
	// weekly reset.
	Origin string `json:"origin" enum:"hand,todo,reset" tstype:"'hand' | 'todo' | 'reset'"`
	// IsVoided is true for an entry that was removed. It is listed, and not
	// counted.
	IsVoided bool `json:"isVoided"`
	// IsEdited is true for an entry that has a record of changes.
	IsEdited bool `json:"isEdited"`
	// CanChange is true when the reader may edit or remove it now.
	CanChange bool `json:"canChange"`
	// EnteredByID is set only when the entry is for one parent and the other
	// parent entered it. Who entered an entry is otherwise not sent.
	EnteredByID *int64 `json:"enteredById,omitempty"`
	// GoalID and GoalTitle say whose entry it is on a list across goals;
	// left out on one goal's list.
	GoalID    *int64 `json:"goalId,omitempty"`
	GoalTitle string `json:"goalTitle,omitempty"`
}

// GoalEntryList is a list of entries, newest first.
type GoalEntryList struct {
	Entries []GoalEntry `json:"entries"`
	// IsMoreForParents is true when a goal the request reached was left out
	// for this reader; always false on one goal's list.
	IsMoreForParents bool `json:"isMoreForParents"`
}
