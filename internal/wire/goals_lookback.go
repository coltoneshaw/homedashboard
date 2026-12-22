package wire

// The look-back (docs/goals/architecture/07-backend-and-api.md section 10.1,
// built by internal/goals/lookback.go): a range of days laid over the
// container tree. It is a read; nothing in it is stored, and every sentence
// is the server's, so a page maps nothing.

// GoalLookbackTrack is one track of a goal in a look-back: how it stood at the
// end, and what happened inside the range.
type GoalLookbackTrack struct {
	TrackID int64 `json:"trackId"`
	// PersonID is left out for the shared or household number.
	PersonID *int64 `json:"personId,omitempty"`
	// Standing is how it stood at the end of the line's days, worded as a
	// tile's standing line is.
	Standing string `json:"standing"`
	// Inside is what happened inside the range: "Hit 9 of 12 weeks · best run
	// 5 weeks". It is empty when nothing is to be said.
	Inside string `json:"inside"`
}

// GoalLookbackLine is one goal in a look-back, listed under one container.
// A goal kept going out of a container that was put away has two lines.
type GoalLookbackLine struct {
	Goal Goal `json:"goal"`
	// ContainerID is the container the line is listed under: the nearest one
	// the reader may see. Left out for a line at the top.
	ContainerID *int64 `json:"containerId,omitempty"`
	// Result is how the goal ended when it was closed inside the range; going
	// otherwise.
	Result string `json:"result" enum:"reached,missed,dropped,replaced,going" tstype:"'reached' | 'missed' | 'dropped' | 'replaced' | 'going'"`
	// Since is "Since March 2026", when the goal began before the range.
	Since string `json:"since"`
	// RunsTo is "Runs to June 2028" or "Still going", when the goal is open
	// at the end of the range.
	RunsTo string `json:"runsTo"`
	// KeptIn is "Still going in Outdoors" on the line under a put-away
	// container for a goal that went on elsewhere. Empty when the reader may
	// not see where.
	KeptIn string              `json:"keptIn"`
	Tracks []GoalLookbackTrack `json:"tracks"`
}

// GoalLookbackRange is one quick pick.
type GoalLookbackRange struct {
	Label string `json:"label"`
	From  string `json:"from" format:"date"`
	To    string `json:"to" format:"date"`
	// ContainerID is set when the pick is a container's own dates.
	ContainerID *int64 `json:"containerId,omitempty"`
}

// GoalLookback is the answer of GET /goal-lookback.
type GoalLookback struct {
	From string `json:"from" format:"date"`
	To   string `json:"to" format:"date"`
	// Containers are the live ones first, in tree order, then those put away
	// that the range touches, newest first. Each one's roll-up is of the
	// lines listed under it at any depth, as of the end of the range or the
	// day it was put away.
	Containers []GoalContainer     `json:"containers"`
	Lines      []GoalLookbackLine  `json:"lines"`
	Ranges     []GoalLookbackRange `json:"ranges"`
	// IsMoreForParents is true when something was left out for this reader.
	IsMoreForParents bool `json:"isMoreForParents"`
}
