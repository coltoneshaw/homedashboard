package google

import (
	"time"
)

// A calendar the stand-in has, and what each sample person's account may do
// with it.
type calendar struct {
	name   string
	events map[string]*event
}

// grant is one calendar an account can see.
type grant struct {
	calendar string
	role     string
	primary  bool
}

// The ids of the calendars. They are addresses, as Google's are, on a domain
// that cannot exist.
const (
	alexCal   = "alex@example.test"
	joCal     = "jo@example.test"
	familyCal = "family@group.example.test"
	fiCal     = "fi@example.test"
	wrenCal   = "wren@example.test"
)

// Accounts are the people who can sign in: each one is a parent's Google
// account, and sees the calendars they were given.
var accounts = map[string][]grant{
	"alex": {
		{calendar: alexCal, role: "owner", primary: true},
		{calendar: familyCal, role: "owner"},
		{calendar: fiCal, role: "owner"},
		{calendar: wrenCal, role: "owner"},
	},
	"jo": {
		{calendar: joCal, role: "owner", primary: true},
		{calendar: familyCal, role: "writer"},
		{calendar: fiCal, role: "writer"},
		{calendar: wrenCal, role: "reader"},
	},
}

// accountNames is the accounts in the order the sign-in page lists them.
var accountNames = []string{"alex", "jo"}

// seed fills the calendars with made-up events dated from today, so there is
// always something on the wall: a few things that happen once, today and in
// the days around it, and the regular things of a week, which begin three
// weeks back and go on for twenty-six weeks.
func (m *Mock) seed(now time.Time) {
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	m.calendars = map[string]*calendar{}
	for id, name := range map[string]string{alexCal: "Alex", joCal: "Jo", familyCal: "Family", fiCal: "Fi", wrenCal: "Wren"} {
		m.calendars[id] = &calendar{name: name, events: map[string]*event{}}
	}

	once := func(cal, id, summary string, day, hour, minute, minutes int) {
		start := today.AddDate(0, 0, day).Add(time.Duration(hour*60+minute) * time.Minute)
		m.add(cal, &event{
			ID: id, Summary: summary,
			Start: timed(start), End: timed(start.Add(time.Duration(minutes) * time.Minute)),
		})
	}
	allDay := func(cal, id, summary string, day, days int) {
		first := today.AddDate(0, 0, day)
		m.add(cal, &event{
			ID: id, Summary: summary,
			Start: when{Date: first.Format(time.DateOnly)}, End: when{Date: first.AddDate(0, 0, days).Format(time.DateOnly)},
		})
	}
	// weekly begins on the first day of that weekday three weeks back or
	// later, and repeats twenty-six times.
	weekly := func(cal, id, summary string, weekday time.Weekday, hour, minute, minutes int) {
		first := today.AddDate(0, 0, -21)
		for first.Weekday() != weekday {
			first = first.AddDate(0, 0, 1)
		}
		start := first.Add(time.Duration(hour*60+minute) * time.Minute)
		m.add(cal, &event{
			ID: id, Summary: summary, Recurrence: []string{"RRULE:FREQ=WEEKLY;COUNT=26"},
			Start: timed(start), End: timed(start.Add(time.Duration(minutes) * time.Minute)),
		})
		// A repeating event repeats in a zone, so a change of clocks keeps its hour.
		m.calendars[cal].events[id].Start.TimeZone = loc.String()
		m.calendars[cal].events[id].End.TimeZone = loc.String()
	}

	once(familyCal, "seed-groceries", "Grocery pickup", 0, 16, 30, 30)
	once(familyCal, "seed-movie", "Movie night", fridayOnOrAfter(today), 19, 0, 120)
	m.calendars[familyCal].events["seed-movie"].Attendees = []attendee{
		{DisplayName: "Alex", Email: "alex@example.test", ResponseStatus: "accepted"},
		{DisplayName: "Jo", Email: "jo@example.test", ResponseStatus: "accepted"},
		{DisplayName: "Fi", Email: "fi@example.test", ResponseStatus: "tentative"},
		{DisplayName: "Wren", Email: "wren@example.test", ResponseStatus: "needsAction"},
	}
	allDay(familyCal, "seed-grandma", "Grandma visits", 6, 3)
	once(familyCal, "seed-dentist", "Dentist, Wren", 2, 15, 30, 45)
	weekly(familyCal, "seed-dinner", "Family dinner", time.Sunday, 18, 0, 90)
	weekly(familyCal, "seed-trash", "Trash and recycling out", time.Thursday, 7, 0, 15)

	once(alexCal, "seed-lunch", "Lunch with Sam", 0, 12, 0, 60)
	once(alexCal, "seed-car", "Car service", 1, 14, 0, 60)
	weekly(alexCal, "seed-planning", "Planning", time.Tuesday, 15, 30, 30)
	weekly(alexCal, "seed-run", "Long run", time.Saturday, 13, 0, 90)

	once(joCal, "seed-cake", "Pick up the cake", 0, 17, 15, 20)
	weekly(joCal, "seed-yoga", "Yoga", time.Monday, 12, 30, 60)
	weekly(joCal, "seed-book", "Book club", time.Wednesday, 19, 30, 90)

	weekly(fiCal, "seed-soccer", "Soccer practice", time.Tuesday, 17, 0, 60)
	weekly(fiCal, "seed-piano", "Piano lesson", time.Wednesday, 16, 0, 45)
	once(fiCal, "seed-game", "Soccer game", saturdayOnOrAfter(today), 13, 0, 90)

	weekly(wrenCal, "seed-swim", "Swim lesson", time.Monday, 16, 30, 45)
	once(wrenCal, "seed-playdate", "Playdate at Max's", 1, 15, 0, 120)
	allDay(wrenCal, "seed-trip", "School trip", 9, 1)
}

// fridayOnOrAfter and saturdayOnOrAfter are how many days from today the
// next one is, today counting.
func fridayOnOrAfter(today time.Time) int { return daysTo(today, time.Friday) }

func saturdayOnOrAfter(today time.Time) int { return daysTo(today, time.Saturday) }

func daysTo(from time.Time, weekday time.Weekday) int {
	return (int(weekday) - int(from.Weekday()) + 7) % 7
}

// timed is an instant as an event's start or end.
func timed(t time.Time) when { return when{DateTime: t.Format(time.RFC3339)} }
