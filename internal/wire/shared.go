package wire

// Todo is one thing for one person to do, whichever feature it comes from.
type Todo struct {
	Source string `json:"source" enum:"chore,task,mealPrep,goal" tstype:"'chore' | 'task' | 'mealPrep' | 'goal'"`
	// ID is the source's own identifier; with Source it names the todo.
	ID       string `json:"id"`
	Title    string `json:"title"`
	PersonID int64  `json:"personId"`
	// HelperIDs are the people who help, such as a team's lead.
	HelperIDs []int64 `json:"helperIds"`
	Done      bool    `json:"done"`
	Due       string  `json:"due" enum:"today,later,month" tstype:"'today' | 'later' | 'month'"`
	// Cadence is set for chores.
	Cadence *string `json:"cadence,omitempty" enum:"weekly,monthly" tstype:"'weekly' | 'monthly'"`
	// Stars is what ticking it earns; zero for anything but a chore.
	Stars int    `json:"stars"`
	Note  string `json:"note"`
}

// TodoList is the answer from GET /api/v1/todos.
type TodoList struct {
	// Date is the local date the list is for, YYYY-MM-DD.
	Date  string `json:"date" format:"date"`
	Items []Todo `json:"items"`
}

// TodoResult is the answer from ticking or un-ticking a todo.
type TodoResult struct {
	Todo Todo `json:"todo"`
	// StarsAdded is negative when an un-tick took stars back.
	StarsAdded  int `json:"starsAdded"`
	StarBalance int `json:"starBalance"`
}

// StarLight is one lit star in the bank, in the colour of whoever earned it.
type StarLight struct {
	// PersonID is absent for a star nobody in particular earned.
	PersonID *int64 `json:"personId,omitempty"`
}

// StarBank is the answer from GET /api/v1/stars.
type StarBank struct {
	Balance  int `json:"balance"`
	SpinCost int `json:"spinCost"`
	// StarsToSpin is how many more the family needs for a spin; zero when
	// there are enough.
	StarsToSpin   int `json:"starsToSpin"`
	AddedThisWeek int `json:"addedThisWeek"`
	// Lights are the most recent stars, at most twenty.
	Lights []StarLight `json:"lights"`
}

// GoalStatus is how a goal is going, in one word of tone and a few of text.
type GoalStatus struct {
	Tone  string `json:"tone" enum:"ok,push,over" tstype:"'ok' | 'push' | 'over'"`
	Label string `json:"label"`
}

// VizCell is one box, day, month or rung of a goal drawing.
type VizCell struct {
	Label string `json:"label"`
	State string `json:"state" enum:"done,planned,open,yes,no,now,soon,current,upcoming" tstype:"'done' | 'planned' | 'open' | 'yes' | 'no' | 'now' | 'soon' | 'current' | 'upcoming'"`
	// Height is 0 to 100, for ladders only.
	Height int `json:"height" minimum:"0" maximum:"100"`
}

// GoalViz is the drawing of a goal's progress, already worked out: the
// frontend draws it and decides nothing.
type GoalViz struct {
	Type   string    `json:"type" enum:"boxes,days,months,ladder,countdown,text" tstype:"'boxes' | 'days' | 'months' | 'ladder' | 'countdown' | 'text'"`
	Total  int       `json:"total"`
	Filled int       `json:"filled"`
	Cells  []VizCell `json:"cells"`
	Value  string    `json:"value"`
	Unit   string    `json:"unit"`
	Text   string    `json:"text"`
}

// GoalSlice is one person's share of one goal, as their dashboard and the
// Today screen show it.
type GoalSlice struct {
	GoalID   int64  `json:"goalId"`
	PersonID int64  `json:"personId"`
	Kind     string `json:"kind" enum:"reach_number,keep_rhythm,follow_plan,stay_under,make_time,look_forward" tstype:"'reach_number' | 'keep_rhythm' | 'follow_plan' | 'stay_under' | 'make_time' | 'look_forward'"`
	// KindLabel is the kind in words, such as "Keep a rhythm".
	KindLabel  string `json:"kindLabel"`
	Title      string `json:"title"`
	ShortTitle string `json:"shortTitle"`
	Caption    string `json:"caption"`
	Segments   int    `json:"segments"`
	Filled     int    `json:"filled"`
	Footer     string `json:"footer"`
	// ActionLabel is the quick-log button's text; empty when the goal has no
	// quick action.
	ActionLabel string  `json:"actionLabel"`
	Viz         GoalViz `json:"viz"`
}
