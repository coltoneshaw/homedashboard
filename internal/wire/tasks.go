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
	// Repeat makes it come back: when it is ticked, the next one is made,
	// due on the rule's next day. It counts from Due, which is today when
	// left out.
	Repeat *Repeat `json:"repeat,omitempty"`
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
	// Repeat sets how it comes back, counted from its day (today when it
	// has none); ClearRepeat makes it happen once.
	Repeat      *Repeat `json:"repeat,omitempty"`
	ClearRepeat bool    `json:"clearRepeat,omitempty"`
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
	// Repeat is how it comes back, counted from StartsOn, and RepeatLabel
	// that in words. Repeat and StartsOn are left out for a to-do that
	// happens once, and RepeatLabel is always sent, empty for one.
	Repeat      *Repeat `json:"repeat,omitempty"`
	StartsOn    *string `json:"startsOn,omitempty" format:"date"`
	RepeatLabel string  `json:"repeatLabel"`
}

// TaskList is the answer from GET /api/v1/tasks: the open tasks and the ones
// ticked in the last seven days.
type TaskList struct {
	Items []Task `json:"items"`
}
