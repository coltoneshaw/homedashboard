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
	Due       string  `json:"due" enum:"late,today,later,month" tstype:"'late' | 'today' | 'later' | 'month'"`
	// Cadence is set for chores.
	Cadence *string `json:"cadence,omitempty" enum:"daily,weekly,monthly,once" tstype:"'daily' | 'weekly' | 'monthly' | 'once'"`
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

// StarLight is one lit star in the bank, in the color of whoever earned it.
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
	// SpentThisWeek is what left the bank this week through spend and spin,
	// less what was given back, never below zero.
	SpentThisWeek int `json:"spentThisWeek"`
	// Lights are the most recent stars, at most twenty.
	Lights []StarLight `json:"lights"`
}
