package wire

import "time"

// CalendarEvent is one thing on the calendar, repeats already written out.
type CalendarEvent struct {
	// ID names the event among the ones in the same answer.
	ID string `json:"id"`
	// Title is what it is, "Busy" for an event of a calendar that only
	// shows its times, or "Appointment" for a health one.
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
	// IsHealth is true for an event of a calendar a parent marked as health.
	// It is sent as "Appointment" with no place; the sheet shows "Private
	// details hidden".
	IsHealth bool `json:"isHealth"`
	// Location is where it is. Empty when there is none, when the words were
	// left out, and for a health event.
	Location string `json:"location"`
	// PersonIDs are whose it is; empty for everyone's.
	PersonIDs []int64 `json:"personIds"`
	// Kind is event, travel, special_date or goal.
	Kind string `json:"kind" enum:"event,travel,special_date,goal" tstype:"'event' | 'travel' | 'special_date' | 'goal'"`
	// TimeLabel is when, in words: "9:30 to 10:15", or "All day".
	TimeLabel string `json:"timeLabel"`
	// StartLabel is when it starts, in words, in the household's zone: the
	// first half of TimeLabel ("9:30"), or "All day" for an all-day event.
	StartLabel string `json:"startLabel"`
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
	// words were left out, and for a health event.
	Location string `json:"location"`
	Notes    string `json:"notes"`
	Link     string `json:"link"`
	// Guests are who is invited.
	Guests []CalendarGuest `json:"guests"`
	// Repeat is how the event repeats, for an occurrence of one that does,
	// read from the repeating event in Google. Left out for an event that
	// does not repeat, for one whose rule is outside what a Repeat holds
	// (several rules, certain months, hourly), and for one Google could not
	// be asked about just now. The web shows such an event as repeating,
	// read only, and sends no rule when it is changed.
	Repeat *Repeat `json:"repeat,omitempty"`
	// RepeatLabel is Repeat in words, empty when Repeat is left out.
	RepeatLabel string `json:"repeatLabel"`
	// Repeats is Repeat as one of the old four, daily, weekly, monthly or
	// yearly, when it is no more than that and a count: left out for a
	// rule on certain days, every other week or until a date.
	Repeats string `json:"repeats,omitempty" enum:"daily,weekly,monthly,yearly" tstype:"'daily' | 'weekly' | 'monthly' | 'yearly'"`
	// RepeatCount is how many times it happens in all, when Repeats is set
	// and it stops after that many. Left out when it goes on or Repeats is left out.
	RepeatCount int `json:"repeatCount,omitempty"`
	// SeenBy is who may see the event, from the rules a parent set on its
	// calendar, so the screen never reads a rule.
	SeenBy CalendarSeenBy `json:"seenBy"`
}

// CalendarSeenBy is who may see an event: everyone, the parents alone, or
// the parents and the people named. A parents' calendar a module locked
// reads as parents.
type CalendarSeenBy struct {
	Audience string `json:"audience" enum:"everyone,parents,people" tstype:"'everyone' | 'parents' | 'people'"`
	// PersonIDs are who is named besides the parents, for people: only
	// people in the family now, in the family's order. Empty otherwise.
	PersonIDs []int64 `json:"personIds"`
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
	// Repeat says how it repeats, from the event's start. Repeats and
	// RepeatCount are shorthand for a plain rule: beside a Repeat they are
	// taken when they say what a read of it answers, and refused when they
	// say something else. Changing a repeating event's rule needs
	// series=true, as Repeats does.
	Repeat *Repeat `json:"repeat,omitempty"`
	// ClearRepeat makes a repeating event happen once, as the first of its
	// occurrences. It needs series=true like any change to how an event
	// repeats, and is refused beside a Repeat or a Repeats that sets a rule.
	// On a new event it means nothing.
	ClearRepeat bool `json:"clearRepeat,omitempty"`
	// Repeats says how it repeats. Adding: left out (or "never"), it
	// happens once. Changing: left out, how it repeats stays as it is;
	// "never" stops a repeating event repeating (it becomes one event, the
	// first of them); daily, weekly, monthly or yearly sets the rule, and
	// starts an event that happens once repeating from its start. A rule
	// is changed for every occurrence, so on a repeating event it needs
	// series=true; given for one occurrence on its own it is refused.
	Repeats string `json:"repeats,omitempty" enum:"daily,weekly,monthly,yearly,never" tstype:"'daily' | 'weekly' | 'monthly' | 'yearly' | 'never'"`
	// RepeatCount is how many times it happens in all, with a Repeats of
	// daily, weekly, monthly or yearly. Left out, it goes on. Ignored
	// without one.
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
	// events: never connected, or lost, or (to a parent reader only) readOnly.
	// Left out when every parent is connected. It names no account and
	// carries no error text.
	NotConnected []CalendarNotConnected `json:"notConnected,omitempty"`
}

// CalendarNotConnected is a parent whose Google calendar is missing from
// the wall.
type CalendarNotConnected struct {
	PersonID int64 `json:"personId"`
	// Reason is never (they have not connected), lost (they did, and the
	// permission was taken back or reading has been failing) or readOnly
	// (they are connected, but did not allow the wall to write events;
	// connecting again fixes it). readOnly is sent to parents only; to anyone
	// else that parent is not listed.
	Reason string `json:"reason" enum:"never,lost,readOnly" tstype:"'never' | 'lost' | 'readOnly'"`
}

// CalendarFeed is one calendar the wall can be fed from, as a parent
// arranges it in Admin.
type CalendarFeed struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// CanWrite is true when adding an event here will work, as far as the
	// server can know: the connected parent may change it at Google, allowed
	// the wall to write events, and the calendar shows everything and is not
	// kept private.
	CanWrite bool `json:"canWrite"`
	// WriteBlock is why CanWrite is false, left out when it is true:
	// readOnlyCalendar (Google lets the parent only read it), readOnlyGrant
	// (the parent did not allow the wall to write events; connecting again
	// fixes it), notShown (it shows only times, or is hidden), private (kept
	// private as health) or notConnected (nobody reads it).
	WriteBlock string `json:"writeBlock,omitempty" enum:"readOnlyCalendar,readOnlyGrant,notShown,private,notConnected" tstype:"'readOnlyCalendar' | 'readOnlyGrant' | 'notShown' | 'private' | 'notConnected'"`
	// PersonID is whose it is on the wall. Left out, everyone's.
	PersonID *int64 `json:"personId,omitempty"`
	// Shows is everything, busy (its times without its words) or hidden
	// (kept off the wall, and not read).
	Shows string `json:"shows" enum:"everything,busy,hidden" tstype:"'everything' | 'busy' | 'hidden'"`
	// IsHealth is true when every event of it goes out as "Appointment" with
	// no place, notes, link or guests.
	IsHealth bool `json:"isHealth"`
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
	// IsHealth marks the calendar as health. Left out, it stays as it is.
	IsHealth *bool `json:"isHealth,omitempty"`
}
