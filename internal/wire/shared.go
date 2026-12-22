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
	// IsPersonNeeded says a tick must be somebody's: ask who it is first.
	IsPersonNeeded bool `json:"isPersonNeeded"`
	// OwnerIDs are the people it belongs to equally; any of them completes
	// it. Empty for a to-do with one person.
	OwnerIDs []int64 `json:"ownerIds"`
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
