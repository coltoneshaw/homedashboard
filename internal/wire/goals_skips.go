package wire

// GoalSkip is a window of a goal that is not time for it: a parent's skip,
// or a gap Goals left when a module it reads could not answer (paused).
type GoalSkip struct {
	ID     int64 `json:"id"`
	GoalID int64 `json:"goalId"`
	// PersonID is the one person on the goal it skips for; left out for
	// everyone on the goal.
	PersonID *int64 `json:"personId,omitempty"`
	FromOn   string `json:"fromOn" format:"date"`
	ToOn     string `json:"toOn" format:"date"`
	Kind     string `json:"kind" enum:"skip,paused" tstype:"'skip' | 'paused'"`
	// Reason is why a parent skipped it; empty for anyone but a parent.
	Reason string `json:"reason"`
	// CreatedByID is who skipped it; left out for a paused gap and for
	// someone no longer in the family.
	CreatedByID *int64 `json:"createdById,omitempty"`
	CreatedAt   string `json:"createdAt" format:"date-time"`
}

// GoalSkipList is a goal's skips, by first day.
type GoalSkipList struct {
	Skips []GoalSkip `json:"skips"`
}

// GoalSkipInput is "Skip this week": the window of the goal that holds a
// day, for one person on it or everyone.
type GoalSkipInput struct {
	GoalID int64 `json:"goalId" minimum:"1"`
	// PersonID is one owner of a goal tracked one each; left out for
	// everyone on the goal.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
	// On is any day in the window to skip: past, today or to come.
	On     string `json:"on" format:"date"`
	Reason string `json:"reason,omitempty" maxLength:"80"`
}
