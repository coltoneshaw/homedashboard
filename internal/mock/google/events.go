package google

import (
	"strconv"
	"strings"
	"time"
)

// when is the start or the end of an event: a day for an all-day event, an
// instant otherwise.
type when struct {
	Date     string `json:"date,omitempty"`
	DateTime string `json:"dateTime,omitempty"`
	// TimeZone is the zone a repeating event repeats in.
	TimeZone string `json:"timeZone,omitempty"`
}

func (w when) allDay() bool { return w.Date != "" }

// instant is when it is. A day is taken as midnight in UTC: good enough to
// put events in order and to say whether one is inside a window.
func (w when) instant(*time.Location) (time.Time, bool) {
	if w.Date != "" && w.DateTime == "" {
		t, err := time.Parse(time.DateOnly, w.Date)
		return t, err == nil
	}
	if w.DateTime != "" && w.Date == "" {
		t, err := time.Parse(time.RFC3339, w.DateTime)
		return t, err == nil
	}
	return time.Time{}, false
}

// zone is where a repeating event repeats: its named zone, or the offset it
// was written with.
func (w when) zone(at time.Time) *time.Location {
	if w.TimeZone != "" {
		if loc, err := time.LoadLocation(w.TimeZone); err == nil {
			return loc
		}
	}
	return at.Location()
}

// attendee is a guest of an event.
type attendee struct {
	DisplayName    string `json:"displayName,omitempty"`
	Email          string `json:"email"`
	ResponseStatus string `json:"responseStatus"`
}

// event is one event as Google gives it. A repeating one carries Recurrence;
// each occurrence read from it names it in RecurringEventID, and one that
// was changed or removed on its own is stored under its own id.
type event struct {
	ID               string     `json:"id"`
	Status           string     `json:"status"`
	Etag             string     `json:"etag"`
	Updated          string     `json:"updated"`
	RecurringEventID string     `json:"recurringEventId,omitempty"`
	Recurrence       []string   `json:"recurrence,omitempty"`
	Summary          string     `json:"summary"`
	Start            when       `json:"start"`
	End              when       `json:"end"`
	Location         string     `json:"location,omitempty"`
	Description      string     `json:"description,omitempty"`
	Attendees        []attendee `json:"attendees,omitempty"`

	// seq is the count of changes it was last changed at, and changed when.
	seq     int
	changed time.Time
}

func (e *event) begins() time.Time {
	t, _ := e.Start.instant(nil)
	return t
}

// overlaps says whether it is, in part, between min and max. A zero one is
// no limit.
func (e *event) overlaps(minimum, maximum time.Time) bool {
	starts, _ := e.Start.instant(nil)
	ends, _ := e.End.instant(nil)
	return (minimum.IsZero() || ends.After(minimum)) && (maximum.IsZero() || starts.Before(maximum))
}

// store keeps an event, new or changed, as the latest change.
func (m *Mock) store(c *calendar, e *event) {
	m.seq++
	e.seq, e.changed = m.seq, m.now()
	e.Etag = `"` + strconv.Itoa(m.seq) + `"`
	e.Updated = e.changed.UTC().Format("2006-01-02T15:04:05.000Z")
	if e.Status == "" {
		e.Status = "confirmed"
	}
	c.events[e.ID] = e
}

// add keeps an event of the seed.
func (m *Mock) add(calendarID string, e *event) { m.store(m.calendars[calendarID], e) }

// maxOccurrences bounds a repeating event that has no end.
const maxOccurrences = 1000

// occurrences writes a repeating event out as the events it is, up to a
// horizon. Only a plain daily, weekly, monthly or yearly rule, with or
// without a count, is understood; anything else is the event once.
func (e *event) occurrences(horizon time.Time) []event {
	every, count := "", maxOccurrences
	for _, rule := range e.Recurrence {
		body, ok := strings.CutPrefix(rule, "RRULE:")
		if !ok {
			continue
		}
		for part := range strings.SplitSeq(body, ";") {
			key, value, _ := strings.Cut(part, "=")
			switch key {
			case "FREQ":
				every = value
			case "COUNT":
				if n, err := strconv.Atoi(value); err == nil && n > 0 {
					count = min(n, maxOccurrences)
				}
			}
		}
	}
	months, days := 0, 0
	switch every {
	case "DAILY":
		days = 1
	case "WEEKLY":
		days = 7
	case "MONTHLY":
		months = 1
	case "YEARLY":
		months = 12
	default:
		count = 1
	}
	starts, ok := e.Start.instant(nil)
	ends, okEnd := e.End.instant(nil)
	if !ok || !okEnd {
		return nil
	}
	var out []event
	for i := range count {
		o := *e
		o.RecurringEventID, o.Recurrence = e.ID, nil
		o.Start.TimeZone, o.End.TimeZone = "", ""
		if e.Start.allDay() {
			from := starts.AddDate(0, i*months, i*days)
			if from.After(horizon) {
				break
			}
			to := from.Add(ends.Sub(starts))
			o.ID = e.ID + "_" + from.Format("20060102")
			o.Start.Date, o.End.Date = from.Format(time.DateOnly), to.Format(time.DateOnly)
		} else {
			loc := e.Start.zone(starts)
			from := starts.In(loc).AddDate(0, i*months, i*days)
			if from.After(horizon) {
				break
			}
			o.ID = e.ID + "_" + from.UTC().Format("20060102T150405Z")
			o.Start.DateTime, o.End.DateTime = from.Format(time.RFC3339), from.Add(ends.Sub(starts)).Format(time.RFC3339)
		}
		out = append(out, o)
	}
	return out
}

// singles is a calendar's events as a reader that asks for singleEvents sees
// them: a repeating event is its occurrences, each as it was changed, and
// cancelled when the whole is.
func (c *calendar) singles(horizon time.Time) []event {
	var out []event
	for _, e := range c.events {
		switch {
		case e.RecurringEventID != "" && c.events[e.RecurringEventID] != nil:
			// Read with the event it belongs to.
		case len(e.Recurrence) > 0:
			made := e.occurrences(horizon)
			for i := range made {
				out = append(out, c.occurrence(e, made[i]))
			}
		default:
			out = append(out, *e)
		}
	}
	return out
}

// occurrence is one occurrence of a repeating event as it stands: the
// exception made to it, if there is one, and cancelled if the event is.
func (c *calendar) occurrence(master *event, generated event) event {
	if master.Status == "cancelled" {
		generated.Status = "cancelled"
		return generated
	}
	if changed, ok := c.events[generated.ID]; ok {
		return *changed
	}
	return generated
}

// find is an event by id: stored as it is, or an occurrence of a repeating
// event, written out.
func (c *calendar) find(id string, horizon time.Time) (event, bool) {
	if e, ok := c.events[id]; ok {
		return *e, true
	}
	masterID, _, ok := cutLast(id, "_")
	master := c.events[masterID]
	if !ok || master == nil || len(master.Recurrence) == 0 {
		return event{}, false
	}
	made := master.occurrences(horizon)
	for i := range made {
		if made[i].ID == id {
			return c.occurrence(master, made[i]), true
		}
	}
	return event{}, false
}

// dropExceptions forgets what was changed in the occurrences of a repeating
// event, for an event that has moved or stopped repeating names them anew.
func (c *calendar) dropExceptions(masterID string) {
	for id, e := range c.events {
		if e.RecurringEventID == masterID {
			delete(c.events, id)
		}
	}
}

func cutLast(s, sep string) (before, after string, found bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+len(sep):], true
}
