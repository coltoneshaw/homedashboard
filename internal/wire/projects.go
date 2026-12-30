package wire

// ProjectTemplate is a kind of project a parent starts from: the rows its
// list begins with, each due some days before the day.
type ProjectTemplate struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Blurb string `json:"blurb"`
	// DayLabel is what the day means: "On" the day, or "Done by" it.
	DayLabel string `json:"dayLabel" enum:"On,Done by" tstype:"'On' | 'Done by'"`
	// IsSaved says a parent saved it; the ones that come with the app are not.
	IsSaved bool `json:"isSaved"`
	// Rows is how many rows its list begins with.
	Rows      int  `json:"rows"`
	HasDinner bool `json:"hasDinner"`
	// Key is a short stable word for one that comes with the app, such as
	// "hosting"; left out for a saved one.
	Key *string `json:"key,omitempty"`
	// Notes are a few short lines the screen puts on a note tile when it
	// places a new project's starting tiles; left out when there are none.
	Notes []string `json:"notes,omitempty" maxItems:"6"`
}

// ProjectTemplates is the answer from GET /api/v1/projects/templates.
type ProjectTemplates struct {
	Templates []ProjectTemplate `json:"templates"`
}

// Project is a named thing with a day that holds a board and a list together.
type Project struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Day  string `json:"day" format:"date"`
	// DayLabel is what the day means: "On" the day, or "Done by" it.
	DayLabel  string  `json:"dayLabel" enum:"On,Done by" tstype:"'On' | 'Done by'"`
	PersonIDs []int64 `json:"personIds"`
	// TemplateID is what it was made from; left out when that is gone.
	TemplateID *int64 `json:"templateId,omitempty"`
	// TemplateKey is the key of a template that comes with the app.
	TemplateKey *string `json:"templateKey,omitempty"`
	// BoardKey is its board, read at GET /boards/{key}.
	BoardKey string `json:"boardKey"`
	// ListID is its list, read at GET /lists/{id}.
	ListID        int64  `json:"listId"`
	State         string `json:"state" enum:"going,over" tstype:"'going' | 'over'"`
	IsForEveryone bool   `json:"isForEveryone"`
	// StartTime and EndTime are its hours on its day, HH:MM, both or
	// neither; left out for a project of the whole day.
	StartTime *string `json:"startTime,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	EndTime   *string `json:"endTime,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	// TimeLabel is its hours in words, as the calendar says an event's:
	// "5:00 to 9:30". Left out with the times.
	TimeLabel *string `json:"timeLabel,omitempty"`
	// Dinner is the night's dinner as the project left it; left out when none
	// was asked for or none could be planned (then NotMade says dinner).
	Dinner *ProjectDinner `json:"dinner,omitempty"`
	// NotMade are the parts asked for that could not be made, such as the
	// dinner when Meals is off. Left out when empty.
	NotMade []string `json:"notMade,omitempty" enum:"dinner" tstype:"Array<'dinner'>"`
}

// ProjectDinner is a project's dinner on the meal plan.
type ProjectDinner struct {
	Date string `json:"date" format:"date"`
	// WasAlreadyPlanned is true when the night had a dinner before the
	// project, which was kept; false when the project planned it.
	WasAlreadyPlanned bool `json:"wasAlreadyPlanned"`
}

// Projects is the answer from GET /api/v1/projects: the ones the reader may
// see, going first, each by its day.
type Projects struct {
	Projects []Project `json:"projects"`
}

// ProjectNew is the body of POST /api/v1/projects.
type ProjectNew struct {
	TemplateID int64  `json:"templateId" minimum:"1"`
	Name       string `json:"name" minLength:"1" maxLength:"60"`
	Day        string `json:"day" format:"date"`
	// PersonIDs are who it is for.
	PersonIDs []int64 `json:"personIds" maxItems:"20"`
	// IsForEveryone shows it, its board and its list to the whole family;
	// otherwise the parents alone see them.
	IsForEveryone bool `json:"isForEveryone"`
	// StartTime and EndTime are its hours on its day, HH:MM, both or
	// neither, the end after the start. Left out, it takes the whole day.
	StartTime *string `json:"startTime,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	EndTime   *string `json:"endTime,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	// WantsDinner plans a dinner on the day, titled with the project's name,
	// when the template has one and the night has none. Ignored for a
	// template without a dinner.
	WantsDinner bool `json:"wantsDinner,omitempty"`
}

// ProjectState is the body of PUT /api/v1/projects/{id}/state.
type ProjectState struct {
	State string `json:"state" enum:"going,over" tstype:"'going' | 'over'"`
}
