package wire

import "time"

// LeaveTime is when one person has to be out of the door today: the start of
// the first event today that involves them and begins before 10:00.
type LeaveTime struct {
	// PersonID is who is leaving.
	PersonID int64 `json:"personId"`
	// Start is when the event starts, in the household's timezone.
	Start time.Time `json:"start"`
	// Title is the event as Calendar shows it to the wall: "Busy" for a
	// calendar that only shows its times, "Appointment" for a health one.
	Title string `json:"title"`
}

// LeaveTimes is the answer from GET /api/v1/today/leave-times.
type LeaveTimes struct {
	// LeaveTimes are sorted by start, then by who comes first in the family.
	// A person with no event before 10:00 is left out.
	LeaveTimes []LeaveTime `json:"leaveTimes"`
}

// PlanItem is one thing on tomorrow's plan.
type PlanItem struct {
	// Kind is the calendar's kind: an ordinary event, a project's day, a
	// trip, a goal's planned night or a contact's date.
	Kind string `json:"kind" enum:"event,project,travel,goal,special_date" tstype:"'event' | 'project' | 'travel' | 'goal' | 'special_date'"`
	// Start is when it starts, in the household's timezone.
	Start time.Time `json:"start"`
	// IsAllDay is true for an event that has no time: the tile says "all day".
	IsAllDay bool `json:"isAllDay"`
	// TimeLabel is when it is, in the calendar's words: "6:30 to 9:00", or
	// "All day" on every day a longer date covers.
	TimeLabel string `json:"timeLabel"`
	// Title is as Calendar shows it to this reader.
	Title string `json:"title"`
	// PersonIDs are who it involves, in the family's order; everyone's
	// events list every active person.
	PersonIDs []int64 `json:"personIds"`
	// Page is where a tap on a date another feature contributes opens, as
	// the web routes it: a project's board, the trips page. Left out for an
	// ordinary event and when this reader may not open that page.
	Page string `json:"page,omitempty"`
}

// TomorrowPlan is the answer from GET /api/v1/today/tomorrow.
type TomorrowPlan struct {
	// Date is tomorrow, YYYY-MM-DD, where the household lives.
	Date string `json:"date" format:"date"`
	// Items are tomorrow's events in start order, all-day ones first, at
	// most 6.
	Items []PlanItem `json:"items"`
	// More is how many further events there are beyond the 6 shown.
	More int `json:"more"`
}

// DayLink says where an item of a person's day opens.
type DayLink struct {
	// Module is the module that owns the thing: calendar or meals.
	Module string `json:"module" enum:"calendar,meals" tstype:"'calendar' | 'meals'"`
	// ID is the thing in that module: the entry id of an event, the date of a
	// dinner.
	ID string `json:"id"`
}

// DayItem is one thing in a person's day: an event of theirs or the family's,
// or tonight's dinner.
type DayItem struct {
	// Kind is an ordinary event, a project's day, a trip, a goal's planned
	// night, a contact's date, or the dinner.
	Kind string `json:"kind" enum:"event,project,travel,goal,special_date,dinner" tstype:"'event' | 'project' | 'travel' | 'goal' | 'special_date' | 'dinner'"`
	// ID names the item among the ones in the answer.
	ID string `json:"id"`
	// Title is as Calendar shows it to this reader ("Busy", "Appointment"),
	// or the dinner's name.
	Title string `json:"title"`
	// StartsAt is when it starts, in the household's timezone. An event that
	// began yesterday keeps its real start, so the screen can clip it.
	StartsAt time.Time `json:"startsAt"`
	// TimeLabel is when it is, in the calendar's words: "6:30 to 9:00",
	// "6:30" for a dinner with no length, or "All day" on every day a longer
	// date covers.
	TimeLabel string `json:"timeLabel"`
	// EndsAt is when it ends; left out for a dinner with no length.
	EndsAt *time.Time `json:"endsAt,omitempty"`
	// IsAllDay is true for an event that has no time.
	IsAllDay bool `json:"isAllDay"`
	// IsFamily is true for an event that is everyone's.
	IsFamily bool `json:"isFamily"`
	// PersonIDs are whose calendar an event is on; empty for everyone's and
	// for a dinner.
	PersonIDs []int64 `json:"personIds"`
	// FeedName is the calendar's name as this reader may see it; empty for a
	// dinner.
	FeedName string `json:"feedName,omitempty"`
	// CookPersonID is who cooks a dinner, left out when nobody is named.
	CookPersonID int64 `json:"cookPersonId,omitempty"`
	// IsCook is true for a dinner this person cooks.
	IsCook bool `json:"isCook"`
	// Link is where it opens; left out for an item with nowhere to open.
	Link *DayLink `json:"link,omitempty"`
	// Page is where a tap on a date another feature contributes opens, as
	// the web routes it: a project's board, the trips page. Left out for an
	// ordinary event, a dinner, and when this reader may not open that page.
	Page string `json:"page,omitempty"`
}

// PersonDay is the answer from GET /api/v1/today/day: one person's day.
type PersonDay struct {
	// Date is today, YYYY-MM-DD, where the household lives.
	Date string `json:"date" format:"date"`
	// Now is the server's clock in the household's timezone. The screen
	// marks what is on now and what is next from it.
	Now time.Time `json:"now"`
	// Items are all-day events first, then by start; the dinner is at its
	// serve time.
	Items []DayItem `json:"items"`
	// IsMoreForParents is true when a calendar was left out for this reader.
	IsMoreForParents bool `json:"isMoreForParents"`
}
