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
}

// ProjectState is the body of PUT /api/v1/projects/{id}/state.
type ProjectState struct {
	State string `json:"state" enum:"going,over" tstype:"'going' | 'over'"`
}
