package wire

import "time"

// CalendarEvent is one thing on the calendar, repeats already written out.
type CalendarEvent struct {
	// ID names the event among the ones in the same answer.
	ID string `json:"id"`
	// Title is what it is, or "Busy" for an event of a calendar that only
	// shows its times.
	Title string    `json:"title"`
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	// IsAllDay events run from midnight to midnight where the household
	// lives.
	IsAllDay bool `json:"isAllDay"`
	// IsFamily is true for an event that is everyone's.
	IsFamily bool `json:"isFamily"`
	// IsMasked is true when the words were left out.
	IsMasked bool `json:"isMasked"`
	// PersonIDs are whose it is; empty for everyone's.
	PersonIDs []int64 `json:"personIds"`
	// Kind is event, travel, special_date or goal.
	Kind string `json:"kind" enum:"event,travel,special_date,goal" tstype:"'event' | 'travel' | 'special_date' | 'goal'"`
	// TimeLabel is when, in words: "9:30 to 10:15", or "All day".
	TimeLabel string `json:"timeLabel"`
}

// CalendarEventList is the answer from GET /api/v1/calendar/events.
type CalendarEventList struct {
	Events []CalendarEvent `json:"events"`
}

// CalendarFeed is one calendar the wall can be fed from, as a parent
// arranges it in Admin.
type CalendarFeed struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// PersonID is whose it is on the wall. Left out, everyone's.
	PersonID *int64 `json:"personId,omitempty"`
	// Shows is everything, busy (its times without its words) or hidden
	// (kept off the wall, and not read).
	Shows string `json:"shows" enum:"everything,busy,hidden" tstype:"'everything' | 'busy' | 'hidden'"`
	// ReadAsPersonID is the parent whose connection it is read through.
	// Left out when that parent has disconnected.
	ReadAsPersonID *int64 `json:"readAsPersonId,omitempty"`
	// SyncedAt is when its events were last read.
	SyncedAt *time.Time `json:"syncedAt,omitempty"`
}

// CalendarFeedList is the answer from GET /api/v1/calendar/feeds.
type CalendarFeedList struct {
	Feeds []CalendarFeed `json:"feeds"`
}

// CalendarFeedInput is what a parent sets for a calendar.
type CalendarFeedInput struct {
	// PersonID is whose it is on the wall. Left out, everyone's.
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
	Shows    string `json:"shows" enum:"everything,busy,hidden" tstype:"'everything' | 'busy' | 'hidden'"`
}
