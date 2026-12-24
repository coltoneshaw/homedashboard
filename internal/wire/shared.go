package wire

import "time"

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
	// DueOn is the day it is due, YYYY-MM-DD. Absent when the source has no
	// day for it.
	DueOn *string `json:"dueOn,omitempty" format:"date"`
	// GivenBy is who gave it to this person. Absent when nobody did or the
	// source does not record it.
	GivenBy *int64 `json:"givenBy,omitempty"`
	// DoneAt is when it was ticked. Absent when it is not done or the source
	// does not record the time.
	DoneAt *time.Time `json:"doneAt,omitempty"`
	// DoneBy is who ticked it, which may be a parent for a kid. Absent when
	// it is not done or the source does not record it.
	DoneBy *int64 `json:"doneBy,omitempty"`
}

// TodoList is the answer from GET /api/v1/todos.
type TodoList struct {
	// Date is the local date the list is for, YYYY-MM-DD.
	Date  string `json:"date" format:"date"`
	Items []Todo `json:"items"`
	// List is the person's list: what their face counts and what is coming
	// up. Present only when personId is asked for and the date is the
	// household's today.
	List *PersonTodoList `json:"list,omitempty"`
}

// PersonTodoList is one person's list. Left is the number on their face and
// is always len(Overdue) + len(Today) + the Count of each notice; ComingUp is
// outside it.
type PersonTodoList struct {
	Left     int          `json:"left"`
	Overdue  []Todo       `json:"overdue"`
	Today    []Todo       `json:"today"`
	Notices  []TodoNotice `json:"notices"`
	ComingUp []Todo       `json:"comingUp"`
}

// TodoNotice is a notice for the person that counts in their number.
type TodoNotice struct {
	ID    int64  `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title"`
	// Module is the module that raised it: where it came from.
	Module string `json:"module"`
	// Detail is the notice's second line. Empty when it has none.
	Detail string `json:"detail"`
	// Level is attention for something to get to, urgent for something that
	// should not wait.
	Level string `json:"level" enum:"attention,urgent" tstype:"'attention' | 'urgent'"`
	// Count is how much of the number it is.
	Count int `json:"count"`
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
