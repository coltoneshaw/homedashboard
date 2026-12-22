package wire

// Putting away, bringing back and doing again
// (docs/goals/architecture/07-backend-and-api.md sections 5.1, 5.3 and 10,
// built by internal/goals/putaway.go and repeat.go).

// GoalPutAwayChoice is what becomes of one open goal inside a container
// being put away: it is closed with an outcome, or kept going in another
// container. A line carries one of the two.
type GoalPutAwayChoice struct {
	GoalID      int64  `json:"goalId" minimum:"1"`
	Outcome     string `json:"outcome,omitempty" enum:"reached,missed,dropped" tstype:"'reached' | 'missed' | 'dropped'"`
	ContainerID *int64 `json:"containerId,omitempty" minimum:"1"`
}

// GoalContainerPutAwayInput puts a container away.
type GoalContainerPutAwayInput struct {
	// Goals is a line for every open goal inside, at any depth.
	Goals []GoalPutAwayChoice `json:"goals" maxItems:"200"`
}

// GoalPutAwayRow is one goal in the Put away list.
type GoalPutAwayRow struct {
	Goal Goal `json:"goal"`
	// EndedLabel is how it ended, in the server's words: "Reached in
	// October", "Ended in December · 9 of 12", "Put away with Summer 2026".
	EndedLabel string `json:"endedLabel"`
	// KeptIn is "Still going in Outdoors" on the row of a goal kept going
	// when its container was put away. Empty when the reader may not see
	// where.
	KeptIn string `json:"keptIn"`
	// CanRepeat is true when it has an end date and no live goal after it.
	CanRepeat bool `json:"canRepeat"`
}

// GoalPutAwayGroup is the goals of one put-away container, or, with no
// container, the closed goals whose container is still live.
type GoalPutAwayGroup struct {
	// Container is left out for the last group.
	Container *GoalContainer   `json:"container,omitempty"`
	Goals     []GoalPutAwayRow `json:"goals"`
}

// GoalPutAwayList is the answer of GET /goal-put-away.
type GoalPutAwayList struct {
	Groups []GoalPutAwayGroup `json:"groups"`
	// IsMoreForParents is true when something was left out for this reader.
	IsMoreForParents bool `json:"isMoreForParents"`
}

// GoalRepeatTarget is a target for one owner of a goal being done again.
type GoalRepeatTarget struct {
	// PersonID is whose; left out for the shared or household number.
	PersonID    *int64 `json:"personId,omitempty" minimum:"1"`
	TargetMilli int64  `json:"targetMilli"`
}

// GoalRepeatInput is what a parent says to do a goal again.
type GoalRepeatInput struct {
	// DueOn is the new end day; left out, the old length again.
	DueOn *string `json:"dueOn,omitempty" format:"date"`
	// ContainerID is where it goes; left out, the old goal's. Required when
	// that one is put away.
	ContainerID *int64 `json:"containerId,omitempty" minimum:"1"`
	// IsSeenByMoreAccepted says yes to a container that shows the goal to
	// more people than saw the old one.
	IsSeenByMoreAccepted bool `json:"isSeenByMoreAccepted,omitempty"`
	// Targets replace a track's target, matched by person.
	Targets []GoalRepeatTarget `json:"targets,omitempty" maxItems:"20"`
	// IsStreakKept says whether the run of weeks goes on. Left out, it is the
	// household setting when no target differs from the old one, and false
	// when one does.
	IsStreakKept *bool `json:"isStreakKept,omitempty"`
}
