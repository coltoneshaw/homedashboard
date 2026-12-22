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
	// Start is when it starts, in the household's timezone.
	Start time.Time `json:"start"`
	// IsAllDay is true for an event that has no time: the tile says "all day".
	IsAllDay bool `json:"isAllDay"`
	// Title is as Calendar shows it to the wall.
	Title string `json:"title"`
	// PersonIDs are who it involves, in the family's order; everyone's
	// events list every active person.
	PersonIDs []int64 `json:"personIds"`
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
