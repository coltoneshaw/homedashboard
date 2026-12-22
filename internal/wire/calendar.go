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
	// EntryID is what to change or remove it by. Left out for a date
	// another feature contributes.
	EntryID int64 `json:"entryId,omitempty"`
	// IsEditable is true for an event of a calendar the dashboard may
	// write to.
	IsEditable bool `json:"isEditable"`
	// IsRepeating is true for one occurrence of an event that repeats.
	// Changing or removing it leaves the others alone.
	IsRepeating bool `json:"isRepeating"`
	// Sources are the calendars the event is on, by person then feed. Always
	// at least one for an event of a calendar; two or more when the same
	// event is on several calendars and was merged into one. Empty for a
	// date another feature contributes.
	Sources []CalendarEventSource `json:"sources"`
}

// CalendarEventSource is one calendar an event is on.
type CalendarEventSource struct {
	FeedID int64 `json:"feedId"`
	// FeedName is the calendar's name, or "Busy" for a calendar that shows
	// only its times.
	FeedName string `json:"feedName"`
	// PersonID is whose calendar it is; left out for the family's.
	PersonID int64 `json:"personId,omitempty"`
}

// CalendarEventDetail is one event with all its calendar says about it, the
// answer from GET /api/v1/calendar/events/{id}.
type CalendarEventDetail struct {
	Event CalendarEvent `json:"event"`
	// Location is where it is, Notes what its calendar says about it, as
	// words alone, and Link its page in that calendar. All empty when the
	// words were left out.
	Location string `json:"location"`
	Notes    string `json:"notes"`
	Link     string `json:"link"`
	// Guests are who is invited.
	Guests []CalendarGuest `json:"guests"`
}

// CalendarGuest is someone invited to an event.
type CalendarGuest struct {
	Name string `json:"name"`
	// Response is what they answered.
	Response string `json:"response" enum:"yes,no,maybe,waiting" tstype:"'yes' | 'no' | 'maybe' | 'waiting'"`
}

// CalendarEventInput is an event as someone writes it. It is written to
// the calendar it belongs to, where it lives.
type CalendarEventInput struct {
	// FeedID is the calendar to add it to. Needed to add one; an event
	// stays on its calendar when it is changed.
	FeedID int64  `json:"feedId,omitempty" minimum:"1"`
	Title  string `json:"title" minLength:"1" maxLength:"300"`
	// Start and End are when. For an all-day event only their days count,
	// where the household lives, and End is the last day it covers.
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	IsAllDay bool      `json:"isAllDay"`
	// Repeats makes a new event repeat from its start. Left out, it
	// happens once. Only when adding.
	Repeats string `json:"repeats,omitempty" enum:"daily,weekly,monthly,yearly" tstype:"'daily' | 'weekly' | 'monthly' | 'yearly'"`
	// RepeatCount is how many times it happens in all. Left out, it goes
	// on.
	RepeatCount int `json:"repeatCount,omitempty" minimum:"2" maximum:"730"`
	// Location is where it is and Notes what to say about it. Left out,
	// each stays as it is; given empty, it is cleared.
	Location *string `json:"location,omitempty" maxLength:"500"`
	Notes    *string `json:"notes,omitempty" maxLength:"4000"`
}

// CalendarEventList is the answer from GET /api/v1/calendar/events.
type CalendarEventList struct {
	Events []CalendarEvent `json:"events"`
	// NotConnected is each parent whose Google calendar is not giving
	// events: never connected, or lost. Empty when every parent is
	// connected. It names no account and carries no error text.
	NotConnected []CalendarNotConnected `json:"notConnected"`
}

// CalendarNotConnected is a parent whose Google calendar is missing from
// the wall.
type CalendarNotConnected struct {
	PersonID int64 `json:"personId"`
	// Reason is never (they have not connected) or lost (they did, and the
	// permission was taken back or reading has been failing).
	Reason string `json:"reason" enum:"never,lost" tstype:"'never' | 'lost'"`
}

// CalendarFeed is one calendar the wall can be fed from, as a parent
// arranges it in Admin.
type CalendarFeed struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// CanWrite is true for a calendar events can be added to: one the
	// connected parent may change.
	CanWrite bool `json:"canWrite"`
	// PersonID is whose it is on the wall. Left out, everyone's.
	PersonID *int64 `json:"personId,omitempty"`
	// Shows is everything, busy (its times without its words) or hidden
	// (kept off the wall, and not read).
	Shows string `json:"shows" enum:"everything,busy,hidden" tstype:"'everything' | 'busy' | 'hidden'"`
	// ReadAsPersonID is the parent whose connection it is read through.
	// Left out when that parent has disconnected.
	ReadAsPersonID *int64 `json:"readAsPersonId,omitempty"`
	// EventCount is how many of its events are kept.
	EventCount int `json:"eventCount"`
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
