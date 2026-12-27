package wire

// GoalHealthCounts is how many tracks under something have each status.
// Tracks, not goals.
type GoalHealthCounts struct {
	OnTrack int `json:"onTrack" minimum:"0"`
	Push    int `json:"push" minimum:"0"`
	Behind  int `json:"behind" minimum:"0"`
	Over    int `json:"over" minimum:"0"`
	None    int `json:"none" minimum:"0"`
}

// GoalByGoal is how many goals stand in each group, each goal in exactly one.
type GoalByGoal struct {
	Paused  int `json:"paused" minimum:"0"`
	Gone    int `json:"gone" minimum:"0"`
	Done    int `json:"done" minimum:"0"`
	Over    int `json:"over" minimum:"0"`
	Behind  int `json:"behind" minimum:"0"`
	Push    int `json:"push" minimum:"0"`
	OnTrack int `json:"onTrack" minimum:"0"`
	None    int `json:"none" minimum:"0"`
}

// GoalRollupPart is one group of a roll-up's chip: "2 to pick up".
type GoalRollupPart struct {
	Tone  string `json:"tone" enum:"quiet,calm,good,attention,alert" tstype:"'quiet' | 'calm' | 'good' | 'attention' | 'alert'"`
	Count int    `json:"count" minimum:"1"`
	Label string `json:"label"`
}

// GoalRollup is how the tracks under something stand, in counts only: no
// percent and no amount is ever added across goals.
type GoalRollup struct {
	Counts GoalHealthCounts `json:"counts"`
	// Worst is the gravest status inside: over, then behind, push, on track;
	// none when nothing inside has one.
	Worst string `json:"worst" enum:"on_track,push,behind,over,none" tstype:"'on_track' | 'push' | 'behind' | 'over' | 'none'"`
	// Label is the chip's sentence, "4 on track · 2 to pick up", empty when
	// nothing inside has a status.
	Label string `json:"label"`
	// Tone is the gravest part's; quiet when there is no part.
	Tone string `json:"tone" enum:"quiet,calm,good,attention,alert" tstype:"'quiet' | 'calm' | 'good' | 'attention' | 'alert'"`
	// Parts are the chip's groups in its order, none with a count of zero.
	Parts []GoalRollupPart `json:"parts"`
	// Paused counts the tracks of goals whose source is paused. They are in
	// no other count and no part.
	Paused int `json:"paused" minimum:"0"`
	// Gone counts the tracks of goals whose pick is gone (their source said
	// missing). They are in no other count and no part.
	Gone int `json:"gone" minimum:"0"`
	// GoalsOpen counts the goals that are not closed, a countdown included.
	GoalsOpen int `json:"goalsOpen" minimum:"0"`
	// GoalsDone counts the open goals whose every number is reached.
	GoalsDone int `json:"goalsDone" minimum:"0"`
	// ByGoal counts each open goal once: paused first, then done, then its
	// gravest status (over, behind, push, on track), none when it has none.
	// The seven add up to goalsOpen.
	ByGoal GoalByGoal `json:"byGoal"`
}

// GoalContainer is a name that holds goals and other containers, up to four
// levels deep.
type GoalContainer struct {
	ID int64 `json:"id"`
	// ParentID is left out for a top container, and for one whose parent
	// the reader may not see.
	ParentID *int64 `json:"parentId,omitempty"`
	Depth    int    `json:"depth" minimum:"1" maximum:"4"`
	Name     string `json:"name"`
	Note     string `json:"note"`
	// Question is what the container asks the family; empty for none.
	Question string `json:"question"`
	// NoteByID and NoteOn say who last wrote the note and on which day;
	// left out when it has no author.
	NoteByID  *int64  `json:"noteById,omitempty"`
	NoteOn    *string `json:"noteOn,omitempty" format:"date"`
	StartOn   *string `json:"startOn,omitempty" format:"date"`
	EndOn     *string `json:"endOn,omitempty" format:"date"`
	SortOrder int     `json:"sortOrder"`
	// PutAwayOn is its own stamp; left out when it was not put away itself.
	PutAwayOn *string `json:"putAwayOn,omitempty" format:"date"`
	// IsPutAway is true when it or a container above it is put away.
	IsPutAway bool `json:"isPutAway"`
	// Path is the containers from the top down to this one, itself last,
	// starting below the nearest one the reader may not see.
	Path   []GoalContainerRef `json:"path"`
	Rollup GoalRollup         `json:"rollup"`
}

// GoalContainerList is the answer of GET /goal-containers: the tree as one
// flat list, each container after the one it is in.
type GoalContainerList struct {
	Containers []GoalContainer `json:"containers"`
	// IsMoreForParents is true when something was left out for this reader.
	IsMoreForParents bool `json:"isMoreForParents"`
}

// GoalContainerDetail is one container with what it directly holds that the
// reader may see.
type GoalContainerDetail struct {
	GoalContainer `tstype:",extends"`
	Containers    []GoalContainer `json:"containers"`
	Goals         []Goal          `json:"goals"`
}

// GoalContainerInput is what making a container takes.
type GoalContainerInput struct {
	// ParentID is the container to make it in; left out for a top container.
	ParentID *int64 `json:"parentId,omitempty" minimum:"1"`
	Name     string `json:"name" minLength:"1" maxLength:"60"`
	Note     string `json:"note,omitempty" maxLength:"2000"`
	// Question is what the container asks the family.
	Question string  `json:"question,omitempty" maxLength:"200"`
	StartOn  *string `json:"startOn,omitempty" format:"date"`
	EndOn    *string `json:"endOn,omitempty" format:"date"`
	// SortOrder is its place among those beside it; left out, it goes last.
	SortOrder *int `json:"sortOrder,omitempty"`
}

// GoalContainerChange is what changing a container takes: all of it, so
// what is left out is cleared (a date) or empty (a note, a question). A
// container does not move, so it has no parent here.
type GoalContainerChange struct {
	Name     string `json:"name" minLength:"1" maxLength:"60"`
	Note     string `json:"note,omitempty" maxLength:"2000"`
	Question string `json:"question,omitempty" maxLength:"200"`
	// StartOn and EndOn are left out for no date.
	StartOn *string `json:"startOn,omitempty" format:"date"`
	EndOn   *string `json:"endOn,omitempty" format:"date"`
	// SortOrder is its place among those beside it.
	SortOrder int `json:"sortOrder"`
}
