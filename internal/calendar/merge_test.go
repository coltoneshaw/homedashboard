package calendar

import (
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

var noon = time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

func local() home.Local { return home.Local{Loc: time.UTC, Today: dates.Of(noon)} }

func ptr(i int64) *int64 { return &i }

func copyOn(id, feedID int64, person *int64, title string, start, end time.Time) event {
	return event{
		ID: id, FeedID: feedID, FeedName: "Calendar " + title, Title: title, StartsAt: start, EndsAt: end,
		PersonID: person, Shows: showsEverything, CanWrite: false,
	}
}

func merged(events ...event) []home.Event {
	// Everyone these events name is in the family.
	active := map[int64]bool{}
	for i := range events {
		if events[i].PersonID != nil {
			active[*events[i].PersonID] = true
		}
	}
	shownEvents := make([]home.Event, 0, len(events))
	for i := range events {
		shownEvents = append(shownEvents, shown(&events[i], local(), active))
	}
	return mergeSame(shownEvents)
}

func TestSameEventOnTwoCalendarsIsOne(t *testing.T) {
	t.Parallel()
	got := merged(
		copyOn(1, 10, ptr(1), "Soccer", noon, noon.Add(time.Hour)),
		copyOn(2, 20, ptr(2), "Soccer", noon, noon.Add(time.Hour)),
	)
	if len(got) != 1 || len(got[0].Sources) != 2 || !slices.Equal(got[0].PersonIDs, []int64{1, 2}) {
		t.Fatalf("exact duplicate: %+v", got)
	}
	if got[0].Sources[0].PersonID != 1 || got[0].Sources[1].PersonID != 2 {
		t.Fatalf("sources are not in order: %+v", got[0].Sources)
	}
}

func TestCapitalsAndSpacesDoNotMakeTwoEvents(t *testing.T) {
	t.Parallel()
	got := merged(
		copyOn(1, 10, ptr(1), "Soccer practice", noon, noon.Add(time.Hour)),
		copyOn(2, 20, ptr(2), "  SOCCER   Practice ", noon, noon.Add(time.Hour)),
	)
	if len(got) != 1 {
		t.Fatalf("capitals and spaces: %+v", got)
	}
}

func TestAMovedTimeIsTwoEvents(t *testing.T) {
	t.Parallel()
	later := noon.Add(15 * time.Minute)
	for name, other := range map[string]event{
		"start": copyOn(2, 20, ptr(2), "Soccer", later, noon.Add(time.Hour)),
		"end":   copyOn(2, 20, ptr(2), "Soccer", noon, later.Add(time.Hour)),
	} {
		got := merged(copyOn(1, 10, ptr(1), "Soccer", noon, noon.Add(time.Hour)), other)
		if len(got) != 2 {
			t.Fatalf("moved %s merged: %+v", name, got)
		}
	}
}

func TestAllDayNeverMergesWithTimed(t *testing.T) {
	t.Parallel()
	day := copyOn(1, 10, ptr(1), "Trip", noon, noon.Add(time.Hour))
	day.AllDay = true
	got := merged(day, copyOn(2, 20, ptr(2), "Trip", noon, noon.Add(time.Hour)))
	if len(got) != 2 {
		t.Fatalf("all-day merged with timed: %+v", got)
	}
}

func TestThreeCalendarsAreOneEventWithThreeSources(t *testing.T) {
	t.Parallel()
	family := copyOn(3, 30, nil, "Dinner", noon, noon.Add(time.Hour))
	family.CanWrite, family.AccountID, family.Granted = true, ptr(1), true
	got := merged(
		copyOn(1, 10, ptr(2), "Dinner", noon, noon.Add(time.Hour)),
		copyOn(2, 20, ptr(1), "Dinner", noon, noon.Add(time.Hour)),
		family,
	)
	if len(got) != 1 || len(got[0].Sources) != 3 {
		t.Fatalf("three calendars: %+v", got)
	}
	e := got[0]
	if e.ID != "feed-3" || e.EntryID != 3 || !e.Editable || !e.Family {
		t.Fatalf("the first editable copy gives the identity: %+v", e)
	}
	if !slices.Equal(e.PersonIDs, []int64{2, 1}) && !slices.Equal(e.PersonIDs, []int64{1, 2}) {
		t.Fatalf("people: %v", e.PersonIDs)
	}
	if e.Sources[0].PersonID != 0 || e.Sources[1].PersonID != 1 || e.Sources[2].PersonID != 2 {
		t.Fatalf("sources order: %+v", e.Sources)
	}
}

func TestAMaskedCopyMergesOnWhatTheWallSees(t *testing.T) {
	t.Parallel()
	hidden := copyOn(1, 10, ptr(1), "Oncology consult", noon, noon.Add(time.Hour))
	hidden.FeedName, hidden.Shows = "Oncology clinic", showsBusy
	open := copyOn(2, 20, ptr(2), "Oncology consult", noon, noon.Add(time.Hour))

	// The wall sees "Busy" and "Oncology consult": two events, and nothing leaks.
	got := merged(hidden, open)
	if len(got) != 2 {
		t.Fatalf("a masked copy merged with an open one: %+v", got)
	}
	for _, e := range got {
		for _, s := range e.Sources {
			if e.Masked && s.Name != "Busy" {
				t.Fatalf("the feed name leaks: %+v", e)
			}
		}
	}

	// Two masked copies look the same to the wall, so they merge, as "Busy".
	other := copyOn(3, 30, ptr(2), "Something else", noon, noon.Add(time.Hour))
	other.FeedName, other.Shows = "Private", showsBusy
	got = merged(hidden, other)
	if len(got) != 1 || got[0].Title != "Busy" || !got[0].Masked || len(got[0].Sources) != 2 {
		t.Fatalf("two masked copies: %+v", got)
	}
	for _, s := range got[0].Sources {
		if s.Name != "Busy" {
			t.Fatalf("the feed name leaks: %+v", got[0].Sources)
		}
	}
}

func TestTwoCopiesOnOneCalendarStayTwo(t *testing.T) {
	t.Parallel()
	got := merged(
		copyOn(1, 10, ptr(1), "Soccer", noon, noon.Add(time.Hour)),
		copyOn(2, 10, ptr(1), "Soccer", noon, noon.Add(time.Hour)),
	)
	if len(got) != 2 {
		t.Fatalf("one calendar's copies merged: %+v", got)
	}
}

func TestTheDetailOfACopyIsTheEventItIsIn(t *testing.T) {
	t.Parallel()
	// Copies 1 and 2 are on one calendar, copy 3 on another. The list has
	// copy 1, and copy 2 merged with copy 3. Asking for copy 2 must not give
	// copy 1 back.
	got := merged(
		copyOn(1, 10, ptr(1), "Soccer", noon, noon.Add(time.Hour)),
		copyOn(2, 10, ptr(1), "Soccer", noon, noon.Add(time.Hour)),
		copyOn(3, 20, ptr(2), "Soccer", noon, noon.Add(time.Hour)),
	)
	two := mergedHolding(got, 2)
	if two == nil || len(two.Sources) != 2 || two.EntryID == 1 {
		t.Fatalf("the event holding copy 2: %+v", two)
	}
	if one := mergedHolding(got, 1); one == nil || len(one.Sources) != 1 || one.EntryID != 1 {
		t.Fatalf("the event holding copy 1: %+v", one)
	}
}
