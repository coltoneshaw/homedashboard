package wire

// TaskInput is the request body for adding a task. The bounds mirror the
// CHECKs on tasks.
type TaskInput struct {
	Title string `json:"title" minLength:"1" maxLength:"120"`
	// PersonID is who it is for.
	PersonID int64 `json:"personId" minimum:"1"`
	// Due is the day it is due. Left out, it stays on the list until done.
	Due  *string `json:"due,omitempty" format:"date"`
	Note string  `json:"note,omitempty" maxLength:"500"`
}

// TaskChange is the request body for changing a task: only what is sent
// changes.
type TaskChange struct {
	Title *string `json:"title,omitempty" minLength:"1" maxLength:"120"`
	// PersonID moves it to someone else. Only a parent may.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
	// Due sets the day it is due; ClearDue takes the day away.
	Due      *string `json:"due,omitempty" format:"date"`
	ClearDue bool    `json:"clearDue,omitempty"`
	Note     *string `json:"note,omitempty" maxLength:"500"`
}

// Task is one task as the edit form reads it.
type Task struct {
	ID        int64   `json:"id"`
	Title     string  `json:"title"`
	PersonID  int64   `json:"personId"`
	Due       *string `json:"due,omitempty" format:"date"`
	Note      string  `json:"note"`
	CreatedBy *int64  `json:"createdById,omitempty"`
	// DoneOn is the day it was ticked, DoneBy who tapped it.
	DoneOn *string `json:"doneOn,omitempty" format:"date"`
	DoneBy *int64  `json:"doneById,omitempty"`
}

// TaskList is the answer from GET /api/v1/tasks: the open tasks and the ones
// ticked in the last seven days.
type TaskList struct {
	Items []Task `json:"items"`
}
