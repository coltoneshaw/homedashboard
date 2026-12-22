package wire

// The weekly reset (docs/goals/architecture/07-backend-and-api.md section
// 5.5, built by internal/year). The reset is a plain read of last week and
// one save of the family's notes; the ticks made at it are ordinary
// GoalEntryInput calls with via "reset".

// GoalResetTrack is one track of a goal as it stood at the end of the week.
type GoalResetTrack struct {
	TrackID int64 `json:"trackId"`
	// Health is on_track, push, behind, over or none.
	Health      string `json:"health" enum:"on_track,push,behind,over,none" tstype:"'on_track' | 'push' | 'behind' | 'over' | 'none'"`
	HealthLabel string `json:"healthLabel" doc:"The chip's words for the health; empty when it has no chip."`
	// Week is how the week stood, in words.
	Week string `json:"week"`
	// NextAsk is what the goal asks for next, in words; empty when it asks
	// for nothing.
	NextAsk string `json:"nextAsk"`
}

// GoalResetRow is one open goal at the reset with the family's note on it.
type GoalResetRow struct {
	Goal   Goal             `json:"goal"`
	Tracks []GoalResetTrack `json:"tracks"`
	// Note is what was said about the goal at the reset; empty with none.
	Note string `json:"note"`
}

// GoalReset is the weekly reset for one week.
type GoalReset struct {
	// Monday is the Monday of the week the answer is for.
	Monday     string         `json:"monday" format:"date"`
	IsFinished bool           `json:"isFinished"`
	Rows       []GoalResetRow `json:"rows"`
}

// GoalResetCheckin is a note on one goal.
type GoalResetCheckin struct {
	GoalID int64 `json:"goalId" minimum:"1"`
	// Note is at most 300 characters; empty takes the note away.
	Note string `json:"note" maxLength:"300"`
}

// GoalResetInput is the whole reset as it is saved: one note per goal and
// whether the family is done.
type GoalResetInput struct {
	Checkins   []GoalResetCheckin `json:"checkins" maxItems:"500"`
	IsFinished bool               `json:"isFinished"`
}
