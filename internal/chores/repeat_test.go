package chores_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A job written with a rule reads back with that rule, the day it starts,
// the rule in words and the nearest old cadence, and that read sent back as
// it came is a valid write that changes nothing.
func TestAJobRepeatsByItsRule(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	rule := &wire.Repeat{Every: "week", Interval: 2, Weekdays: 4}
	resp := apitest.Do(t, w.parent, http.MethodPost, jobsPath,
		wire.ChoreJobInput{Title: "Mop", Repeat: rule, PersonID: &w.fiID, Stars: 2, DayPart: "anytime"})
	apitest.WantStatus(t, resp, http.StatusCreated)
	got := apitest.Decode[wire.ChoreJob](t, resp)
	if got.Repeat == nil || *got.Repeat != *rule || got.StartsOn == nil || *got.StartsOn != apitest.Today ||
		got.RepeatLabel == "" || got.Cadence != "weekly" || got.DueWeekday == nil || *got.DueWeekday != 3 {
		t.Fatalf("read = %+v", got)
	}

	resp = apitest.Do(t, w.parent, http.MethodPut, jobsPath+"/"+strconv.FormatInt(got.ID, 10), got.ChoreJobInput)
	apitest.WantStatus(t, resp, http.StatusOK)
	again := apitest.Decode[wire.ChoreJob](t, resp)
	if *again.Repeat != *rule || *again.StartsOn != *got.StartsOn || again.RepeatLabel != got.RepeatLabel {
		t.Fatalf("sent back = %+v, want %+v", again, got)
	}
}

// A cadence or dueWeekday beside a rule is taken when it says what the rule
// answers and refused when it says something else.
func TestACadenceBesideARuleMustAgree(t *testing.T) {
	t.Parallel()
	wednesday, thursday := 3, 4
	week := wire.Repeat{Every: "week", Interval: 1, Weekdays: 4}
	month := wire.Repeat{Every: "month", Interval: 1, MonthDay: 5}
	const differ = "The cadence says something different from how often it repeats."
	tests := []struct {
		name     string
		rule     wire.Repeat
		cadence  string
		due      *int
		status   int
		sentence string
	}{
		{"a rule alone", week, "", nil, http.StatusCreated, ""},
		{"weekly beside a week rule", week, "weekly", nil, http.StatusCreated, ""},
		{"weekly and its day beside a week rule", week, "weekly", &wednesday, http.StatusCreated, ""},
		{"its day alone beside a week rule", week, "", &wednesday, http.StatusCreated, ""},
		{"monthly beside a month rule", month, "monthly", nil, http.StatusCreated, ""},
		{"daily beside a week rule", week, "daily", nil, http.StatusUnprocessableEntity, differ},
		{"once beside a week rule", week, "once", nil, http.StatusUnprocessableEntity, differ},
		{"weekly beside a month rule", month, "weekly", nil, http.StatusUnprocessableEntity, differ},
		{"another day beside a week rule", week, "weekly", &thursday, http.StatusUnprocessableEntity, differ},
		{"a day beside a month rule", month, "", &wednesday, http.StatusUnprocessableEntity, differ},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			rule := tt.rule
			in := wire.ChoreJobInput{
				Title: "Mop", Repeat: &rule, Cadence: tt.cadence, DueWeekday: tt.due,
				PersonID: &w.fiID, Stars: 1, DayPart: "anytime",
			}
			resp := apitest.Do(t, w.parent, http.MethodPost, jobsPath, in)
			if tt.status == http.StatusCreated {
				apitest.WantStatus(t, resp, tt.status)
				if got := apitest.Decode[wire.ChoreJob](t, resp); *got.Repeat != tt.rule {
					t.Fatalf("rule = %+v, want %+v", *got.Repeat, tt.rule)
				}
				return
			}
			if got := apitest.WantProblem(t, resp, tt.status); got != tt.sentence {
				t.Fatalf("sentence %q, want %q", got, tt.sentence)
			}
		})
	}
}

// A job sent with neither a rule nor a cadence is a one-off, held to the
// one-off rules as if it said "once".
func TestABareJobIsAOneOff(t *testing.T) {
	t.Parallel()
	due, starts := "2026-12-18", apitest.Today
	tests := []struct {
		name     string
		dueOn    *string
		startsOn *string
		person   bool
		status   int
		sentence string
	}{
		{"nothing said", nil, nil, false, http.StatusCreated, ""},
		{"a day it is due", &due, nil, false, http.StatusCreated, ""},
		{"someone to do it", nil, nil, true, http.StatusUnprocessableEntity, "A one-off job is up for grabs, so it has no one."},
		{"a day it starts", nil, &starts, false, http.StatusUnprocessableEntity, "Only a job that repeats has a day it starts."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			in := wire.ChoreJobInput{Title: "Shed", DueOn: tt.dueOn, StartsOn: tt.startsOn, Stars: 1, DayPart: "anytime"}
			if tt.person {
				in.PersonID = &w.fiID
			}
			resp := apitest.Do(t, w.parent, http.MethodPost, jobsPath, in)
			if tt.status != http.StatusCreated {
				if got := apitest.WantProblem(t, resp, tt.status); got != tt.sentence {
					t.Fatalf("sentence %q, want %q", got, tt.sentence)
				}
				return
			}
			apitest.WantStatus(t, resp, tt.status)
			got := apitest.Decode[wire.ChoreJob](t, resp)
			if got.Cadence != "once" || got.Repeat != nil || got.StartsOn != nil || (got.DueOn == nil) != (tt.dueOn == nil) {
				t.Fatalf("read = %+v", got)
			}
		})
	}
}

// A job whose start is still ahead is not up yet; one that started today
// reads its rule back over the days before, so this week is as it was.
func TestAJobIsUpFromItsStart(t *testing.T) {
	t.Parallel()
	ahead, past := "2027-01-04", "2026-12-07"
	tests := []struct {
		name     string
		startsOn *string
		date     string
		status   int
	}{
		{"a start still ahead holds it back", &ahead, "", http.StatusConflict},
		{"a start today reads back a week", nil, past, http.StatusOK},
		{"a start today is up today", nil, "", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			id := w.job(t, wire.ChoreJobInput{
				Title: "Water", Repeat: &wire.Repeat{Every: "day", Interval: 1}, StartsOn: tt.startsOn,
				PersonID: &w.fiID, Stars: 1,
			})
			tick(t, w.parent, id, tt.date, nil, tt.status)
		})
	}
}

// A parent who changes a job's rule after it was ticked can tick the new
// rule's time on the same day as an old tick: a tick is found by its block and
// its day together, so the old one neither stands for the new time nor blocks
// it, and both keep their stars.
func TestANewRuleTicksBesideAnOldTick(t *testing.T) {
	t.Parallel()
	day := wire.Repeat{Every: "day", Interval: 1}
	week := wire.Repeat{Every: "week", Interval: 1}
	tests := []struct {
		name          string
		first, second wire.Repeat
	}{
		{"daily, then weekly any day", day, week},
		{"weekly any day, then daily", week, day},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			starts, sunday := "2026-11-30", "2026-12-13"
			first := tt.first
			in := wire.ChoreJobInput{Title: "Mop", Repeat: &first, StartsOn: &starts, PersonID: &w.fiID, Stars: 2, DayPart: "anytime"}
			id := w.job(t, in)
			if got := tick(t, w.parent, id, sunday, nil, http.StatusOK); got.StarsAdded != 2 || !got.Item.IsDone {
				t.Fatalf("first tick = %+v", got)
			}

			second := tt.second
			in.Repeat = &second
			resp := apitest.Do(t, w.parent, http.MethodPut, jobsPath+"/"+strconv.FormatInt(id, 10), in)
			apitest.WantStatus(t, resp, http.StatusOK)
			if got := tick(t, w.parent, id, sunday, nil, http.StatusOK); got.StarsAdded != 2 || !got.Item.IsDone {
				t.Fatalf("tick under the new rule = %+v", got)
			}
		})
	}
}

// A job is up for its rule's time on the board: Monday's missed time of a
// Mon, Wed, Fri job is late on Tuesday and gone on Wednesday, the 31st falls
// on a short month's last day, and nothing is up after a count or an end.
func TestAJobIsUpForItsRulesTime(t *testing.T) {
	t.Parallel()
	monWedFri := wire.Repeat{Every: "week", Interval: 1, Weekdays: 1 | 4 | 16}
	fourTimes, ending := monWedFri, monWedFri
	fourTimes.Count = 4
	ending.EndsOn = "2026-12-04"
	thirtyFirst := wire.Repeat{Every: "month", Interval: 1, MonthDay: 31}
	threeDays := wire.Repeat{Every: "day", Interval: 1, Count: 3}
	tests := []struct {
		name     string
		rule     wire.Repeat
		startsOn string
		on       string
		due      string
		dueOn    string // empty: none
	}{
		{"Mon, Wed, Fri: Monday's is late on Tuesday", monWedFri, "2026-11-30", "2026-12-01", "late", "2026-11-30"},
		{"Mon, Wed, Fri: Monday's has lapsed on Wednesday", monWedFri, "2026-11-30", "2026-12-02", "today", "2026-12-02"},
		{"Mon, Wed, Fri: Wednesday's is late on Thursday", monWedFri, "2026-11-30", "2026-12-03", "late", "2026-12-02"},
		{"Mon, Wed, Fri: Friday's is late on Sunday", monWedFri, "2026-11-30", "2026-12-06", "late", "2026-12-04"},
		{"the 31st is ahead on Feb 27", thirtyFirst, "2026-12-31", "2027-02-27", "later", "2027-02-28"},
		{"the 31st falls on Feb 28", thirtyFirst, "2026-12-31", "2027-02-28", "today", "2027-02-28"},
		{"the 31st lapses with February", thirtyFirst, "2026-12-31", "2027-03-01", "later", "2027-03-31"},
		{"4 times: the 4th is late after it", fourTimes, "2026-11-30", "2026-12-08", "late", "2026-12-07"},
		{"4 times: the 4th is late to its week's end", fourTimes, "2026-11-30", "2026-12-13", "late", "2026-12-07"},
		{"4 times: nothing after the 4th's week", fourTimes, "2026-11-30", "2026-12-14", "later", ""},
		{"an end: nothing after it", ending, "2026-11-30", "2026-12-07", "later", ""},
		{"weekly any day, twice: nothing in a 3rd week", wire.Repeat{Every: "week", Interval: 1, Count: 2}, "2026-11-30", "2026-12-19", "later", ""},
		{"3 days: the 3rd is today", threeDays, "2026-12-01", "2026-12-03", "today", ""},
		{"3 days: nothing after the 3rd", threeDays, "2026-12-01", "2026-12-04", "later", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			rule, starts := tt.rule, tt.startsOn
			id := w.job(t, wire.ChoreJobInput{Title: "Mop", Repeat: &rule, StartsOn: &starts, PersonID: &w.fiID, Stars: 2, DayPart: "anytime"})
			for _, it := range personJobs(w.board(t, w.parent, "?date="+tt.on), w.fiID) {
				if it.ID != id {
					continue
				}
				if it.Due != tt.due || (it.DueOn == nil) != (tt.dueOn == "") || it.DueOn != nil && *it.DueOn != tt.dueOn {
					t.Fatalf("due %s on %v, want %s on %q", it.Due, it.DueOn, tt.due, tt.dueOn)
				}
				return
			}
			t.Fatal("the job is not on the board")
		})
	}
}

// A day's job says the stretch it is due in and whether it falls every day,
// as the My jobs tile has always worded today's four cadences.
func TestAJobSaysItsStretch(t *testing.T) {
	t.Parallel()
	thursday := 4
	tests := []struct {
		name       string
		cadence    string
		dueWeekday *int
		rule       *wire.Repeat
		stretch    string
		alone      string // StretchName
		isEveryDay bool
	}{
		{"daily", "daily", nil, nil, "", "", true},
		{"weekly on a day", "weekly", &thursday, nil, "This week", "This week", false},
		{"weekly any day", "weekly", nil, nil, "This week", "This week", false},
		{"monthly", "monthly", nil, nil, "This month, any day", "This month", false},
		{"every 2 weeks", "", nil, &wire.Repeat{Every: "week", Interval: 2}, "These 2 weeks", "These 2 weeks", false},
		{"every 3 months", "", nil, &wire.Repeat{Every: "month", Interval: 3}, "These 3 months, any day", "These 3 months", false},
		{"monthly on the 15th", "", nil, &wire.Repeat{Every: "month", Interval: 1, MonthDay: 15}, "This month", "This month", false},
		{"yearly", "", nil, &wire.Repeat{Every: "year", Interval: 1}, "This year", "This year", false},
		{"Mon, Wed, Fri", "", nil, &wire.Repeat{Every: "week", Interval: 1, Weekdays: 1 | 4 | 16}, "This week", "This week", false},
		{"every 3 days", "", nil, &wire.Repeat{Every: "day", Interval: 3}, "", "", false},
		{"a one-off", "", nil, nil, "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			in := wire.ChoreJobInput{Title: "Mop", Cadence: tt.cadence, DueWeekday: tt.dueWeekday, Repeat: tt.rule, Stars: 2, DayPart: "anytime"}
			if tt.cadence != "" || tt.rule != nil {
				in.PersonID = &w.fiID
			}
			id := w.job(t, in)
			b := w.board(t, w.parent, "")
			items := append(personJobs(b, w.fiID), b.Grabs...)
			for _, it := range items {
				if it.ID == id {
					if it.StretchLabel != tt.stretch || it.StretchName != tt.alone || it.IsEveryDay != tt.isEveryDay {
						t.Fatalf("stretch %q, name %q, every day %v; want %q, %q, %v", it.StretchLabel, it.StretchName, it.IsEveryDay, tt.stretch, tt.alone, tt.isEveryDay)
					}
					return
				}
			}
			t.Fatal("the job is not on the board")
		})
	}
}
