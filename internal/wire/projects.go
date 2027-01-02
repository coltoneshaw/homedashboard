package wire

import "encoding/json"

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
	// Rows is how many rows its lists begin with, all lists together.
	Rows int `json:"rows"`
	// Lists is how many lists it begins with, the tasks list among them.
	Lists     int  `json:"lists"`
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

// Project is a named thing, with a day or none, that holds a board and a
// list together.
type Project struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// Day is its day; left out for a project with none, such as a room redo.
	Day *string `json:"day,omitempty" format:"date"`
	// DayLabel is what the day means: "On" the day, or "Done by" it. Left
	// out with the day.
	DayLabel  *string `json:"dayLabel,omitempty" enum:"On,Done by" tstype:"'On' | 'Done by'"`
	PersonIDs []int64 `json:"personIds"`
	// TemplateID is what it was made from; left out when that is gone.
	TemplateID *int64 `json:"templateId,omitempty"`
	// TemplateKey is the key of a template that comes with the app.
	TemplateKey *string `json:"templateKey,omitempty"`
	// BoardKey is its board, read at GET /boards/{key}.
	BoardKey string `json:"boardKey"`
	// Lists are its lists in use, each read at GET /lists/{id}: the tasks
	// list first, then in the order added or brought back.
	Lists []ProjectList `json:"lists" minItems:"1" maxItems:"6"`
	// PutAwayLists are the lists a parent put away, the oldest first, each
	// brought back at POST /projects/{id}/lists/{listId}/back. Sent to a
	// parent only, and left out when empty.
	PutAwayLists  []ProjectListAway `json:"putAwayLists,omitempty" maxItems:"20"`
	State         string            `json:"state" enum:"going,over" tstype:"'going' | 'over'"`
	IsForEveryone bool              `json:"isForEveryone"`
	// StartTime and EndTime are its hours on its day, HH:MM, both or
	// neither; left out for a project of the whole day or with no day.
	StartTime *string `json:"startTime,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	EndTime   *string `json:"endTime,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	// TimeLabel is its hours in words, as the calendar says an event's:
	// "5:00 to 9:30". Left out with the times.
	TimeLabel *string `json:"timeLabel,omitempty"`
	// Dinner is the night's dinner as the project left it; left out when none
	// was asked for or none could be planned (then NotMade says dinner). Its
	// date is the night it was planned for, which stays when the day moves.
	Dinner *ProjectDinner `json:"dinner,omitempty"`
	// NotMade are the parts asked for that could not be made, such as the
	// dinner when Meals is off or the project has no day. Left out when empty.
	NotMade []string `json:"notMade,omitempty" enum:"dinner" tstype:"Array<'dinner'>"`
	// Goals are the goals it links to that the reader may see, the first
	// linked first. Left out when there are none, so a project with no link
	// and one whose links the reader may not see are sent the same.
	Goals []ProjectGoal `json:"goals,omitempty"`
	// Money is the budget category it links to, sent to a parent alone.
	// Left out for anyone else, so a project with a link and one without
	// are sent them the same.
	Money *ProjectMoney `json:"money,omitempty"`
	// Guests are the contacts coming to it that the reader may see, the
	// first added first. Left out when there are none, so a project with
	// no guest and one whose guests the reader may not see are sent the
	// same. A guest is only coming: never one of the household.
	Guests []ProjectGuest `json:"guests,omitempty"`
}

// ProjectMoney is the budget category a project links to: the budget app's
// id for it and nothing else. The screen reads its name and amounts from
// Money (GET /money/categories/{ref}).
type ProjectMoney struct {
	Ref string `json:"ref" minLength:"1" maxLength:"100"`
	// IsGone says Money no longer has the category (or hides it), so the
	// screen can say so and offer to clear it. Left out otherwise.
	IsGone bool `json:"isGone,omitempty"`
}

// ProjectMoneyInput links a project to a budget category.
type ProjectMoneyInput struct {
	Ref string `json:"ref" minLength:"1" maxLength:"100" doc:"The budget app's own id for the category."`
}

// ProjectGuestInput is the body of POST /projects/{id}/guests.
type ProjectGuestInput struct {
	ContactID int64 `json:"contactId" minimum:"1" doc:"The contact's id, from People."`
}

// ProjectGuest is a contact coming to a project: a contact id, never a
// household person's.
type ProjectGuest struct {
	ContactID int64  `json:"contactId" minimum:"1"`
	Name      string `json:"name"`
}

// ProjectGoal is a goal a project links to. The screen shows it as the goal
// tile (goals.goal, settings {seriesId}), which reads the goal from Goals.
type ProjectGoal struct {
	// SeriesID is the goal's series, as a goal tile follows it.
	SeriesID int64 `json:"seriesId" minimum:"1"`
}

// ProjectList is one of a project's lists.
type ProjectList struct {
	ListID int64  `json:"listId"`
	Name   string `json:"name"`
	// IsTasks says it is the project's tasks list, made from the template's
	// rows, which stays while the project is going.
	IsTasks bool `json:"isTasks"`
}

// ProjectListAway is a list a parent put away from a project.
type ProjectListAway struct {
	ListID int64  `json:"listId"`
	Name   string `json:"name"`
}

// ProjectListNew is the body of POST /api/v1/projects/{id}/lists.
type ProjectListNew struct {
	Name string `json:"name" minLength:"1" maxLength:"60"`
	// UsesPrice gives the list a price on each row, and its totals.
	UsesPrice bool `json:"usesPrice,omitempty"`
}

// ProjectListChange is the body of PATCH /api/v1/projects/{id}/lists/{listId}.
type ProjectListChange struct {
	Name string `json:"name" minLength:"1" maxLength:"60"`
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
	// Day is its day; left out, it has none, and its rows have no day.
	Day *string `json:"day,omitempty" format:"date"`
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

// ProjectChange is the body of PATCH /api/v1/projects/{id}: each field left
// out is kept. ClearDay takes the day and its hours away; ClearTime makes it
// a project of the whole day. Each is refused beside what it clears.
type ProjectChange struct {
	Name *string `json:"name,omitempty" minLength:"1" maxLength:"60"`
	// Day moves the project. Moving it from one date to another moves each
	// open row of its list that has a day by as many days.
	Day      *string `json:"day,omitempty" format:"date"`
	ClearDay bool    `json:"clearDay,omitempty"`
	// StartTime and EndTime are its hours on its day, HH:MM, both or
	// neither, the end after the start. They need a day.
	StartTime *string `json:"startTime,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	EndTime   *string `json:"endTime,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	ClearTime bool    `json:"clearTime,omitempty"`
}

// ProjectChanged is the answer from PATCH /api/v1/projects/{id}: the project
// as it is now and how many rows of its list moved with its day.
type ProjectChanged struct {
	Project   Project `json:"project"`
	RowsMoved int     `json:"rowsMoved" minimum:"0"`
}

// ProjectState is the body of PUT /api/v1/projects/{id}/state.
type ProjectState struct {
	State string `json:"state" enum:"going,over" tstype:"'going' | 'over'"`
}

// ProjectTemplateRow is one row a template's list begins with.
type ProjectTemplateRow struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Note string `json:"note"`
	// DaysBefore is how many days before the project's day the row falls.
	DaysBefore int `json:"daysBefore" minimum:"0" maximum:"365"`
	// Who is whom the row is handed to when a project is made.
	Who string `json:"who" enum:"anyone,parent" tstype:"'anyone' | 'parent'"`
}

// TemplateTile is a tile a saved template's board had, for the screen to
// place on a new project's board with PUT /boards/{key}. It has no id: the
// screen gives one when placing.
type TemplateTile struct {
	Widget string `json:"widget"`
	Size   string `json:"size"`
	// IsRowStart says the tile begins a row.
	IsRowStart bool `json:"isRowStart,omitempty"`
	// Settings is the widget's own JSON, with each top-level key that held
	// the old project's own value taken out (FromProject).
	Settings json.RawMessage `json:"settings,omitempty"`
	// FromProject names the settings keys the screen sets from the new
	// project: listId its list, boardKey its board, day its day, people its
	// person ids, title its name. Left out when none.
	FromProject []string `json:"fromProject,omitempty" enum:"listId,boardKey,day,people,title" tstype:"Array<'listId' | 'boardKey' | 'day' | 'people' | 'title'>"`
	// ListAt is which of the template's lists the tile's listId is, by its
	// place in lists (0 is the tasks list): the screen sets listId to the new
	// project's list at that place. Set only when FromProject has listId.
	ListAt *int `json:"listAt,omitempty" minimum:"0" maximum:"5"`
}

// ProjectTemplateList is one list a template begins with: the tasks list
// first, with no name of its own (it takes the project's), then each other
// list a project made from it gets.
type ProjectTemplateList struct {
	ID int64 `json:"id"`
	// Name is left out for the tasks list.
	Name    *string `json:"name,omitempty"`
	IsTasks bool    `json:"isTasks"`
	// UsesPrice says the list's rows take a price; never the tasks list's.
	UsesPrice bool                 `json:"usesPrice"`
	Rows      []ProjectTemplateRow `json:"rows"`
}

// ProjectTemplateDetail is the answer from GET
// /api/v1/projects/templates/{id}: a template, its lists in order, the tasks
// list first, and the tiles a saved one keeps (none for one that comes with
// the app).
type ProjectTemplateDetail struct {
	Template ProjectTemplate       `json:"template"`
	Lists    []ProjectTemplateList `json:"lists"`
	Tiles    []TemplateTile        `json:"tiles"`
}

// ProjectTemplateSave is the body of POST /api/v1/projects/{id}/template.
type ProjectTemplateSave struct {
	Name  string `json:"name" minLength:"1" maxLength:"60"`
	Blurb string `json:"blurb,omitempty" maxLength:"120"`
}

// ProjectTemplateChange is the body of PATCH
// /api/v1/projects/templates/{id}: each field left out is kept.
type ProjectTemplateChange struct {
	Name     *string `json:"name,omitempty" minLength:"1" maxLength:"60"`
	Blurb    *string `json:"blurb,omitempty" maxLength:"120"`
	DayLabel *string `json:"dayLabel,omitempty" enum:"On,Done by" tstype:"'On' | 'Done by'"`
	// Notes replaces the note lines: at most 6, each 1 to 80 characters.
	Notes     *[]string `json:"notes,omitempty" maxItems:"6"`
	HasDinner *bool     `json:"hasDinner,omitempty"`
}

// ProjectTemplateRowNew is one row in PUT /api/v1/projects/templates/{id}/lists.
type ProjectTemplateRowNew struct {
	Name       string `json:"name" minLength:"1" maxLength:"120"`
	Note       string `json:"note,omitempty" maxLength:"200"`
	DaysBefore int    `json:"daysBefore" minimum:"0" maximum:"365"`
	// Who is "parent" only on the tasks list: rows of the other lists are
	// never handed out.
	Who string `json:"who" enum:"anyone,parent" tstype:"'anyone' | 'parent'"`
}

// ProjectTemplateListNew is one list in PUT
// /api/v1/projects/templates/{id}/lists.
type ProjectTemplateListNew struct {
	// ID keeps a list the template has, and the tiles on it; a list sent
	// without one is new. The first list is the tasks list.
	ID *int64 `json:"id,omitempty" minimum:"1"`
	// Name is left out for the tasks list and needed for every other.
	Name      *string                 `json:"name,omitempty" minLength:"1" maxLength:"60"`
	UsesPrice bool                    `json:"usesPrice,omitempty"`
	Rows      []ProjectTemplateRowNew `json:"rows" maxItems:"40"`
}

// ProjectTemplateLists is the body of PUT
// /api/v1/projects/templates/{id}/lists: every list, in order, the tasks list
// first. A list the template had that is not sent is removed, with its rows
// and the tiles on it.
type ProjectTemplateLists struct {
	Lists []ProjectTemplateListNew `json:"lists" minItems:"1" maxItems:"6"`
}
