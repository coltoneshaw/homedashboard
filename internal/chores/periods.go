package chores

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// lastDays is how many days at the end of a month a monthly job turns from
// "this month" to "today".
const lastDays = 7

// periodStart is the first day of the period a tick on date counts for: the
// day for a daily job, the Monday for a weekly one, the 1st for a monthly
// one. A one-off has no period of its own, so it is the day it is done.
func periodStart(j *job, date dates.Date) dates.Date {
	switch j.Cadence {
	case "weekly":
		return date.Monday()
	case "monthly":
		return date.MonthStart()
	default:
		return date
	}
}

// due says how pressing a job is on date, and the day it is due when it has
// one.
func due(j *job, date dates.Date) (string, *dates.Date) {
	switch j.Cadence {
	case "weekly":
		if j.DueWeekday == nil {
			if date.Weekday() == 7 {
				return home.DueToday, nil
			}
			return home.DueLater, nil
		}
		day := date.Monday().AddDays(*j.DueWeekday - 1)
		return byDay(day, date), &day
	case "once":
		if j.DueOn == nil {
			return home.DueLater, nil
		}
		return byDay(*j.DueOn, date), j.DueOn
	case "monthly":
		if date.Day > date.DaysInMonth()-lastDays {
			return home.DueToday, nil
		}
		return home.DueMonth, nil
	default:
		return home.DueToday, nil
	}
}

func byDay(day, date dates.Date) string {
	switch {
	case day.Before(date):
		return home.DueLate
	case day == date:
		return home.DueToday
	default:
		return home.DueLater
	}
}

// ticksOf is the ticks that belong to one job.
func ticksOf(all []tick, jobID int64) []tick {
	var out []tick
	for i := range all {
		if all[i].JobID == jobID {
			out = append(out, all[i])
		}
	}
	return out
}

// currentTick is the tick that makes a job done on date: the one for its
// period, or for a one-off the one it has.
func currentTick(j *job, date dates.Date, ticks []tick) *tick {
	period := periodStart(j, date)
	for i := range ticks {
		if ticks[i].JobID != j.ID {
			continue
		}
		if j.Cadence == "once" || ticks[i].PeriodStart == period {
			return &ticks[i]
		}
	}
	return nil
}

// shows says whether a job belongs on a screen that covers from to to. A
// one-off that is done is gone from every day but the one it was done on.
func shows(j *job, t *tick, from, to dates.Date) bool {
	return j.Cadence != "once" || t == nil || t.TickedOn.Between(from, to)
}

// itemFor draws a job for date. ticks holds the job's ticks.
func itemFor(j *job, date dates.Date, ticks []tick) wire.ChoreItem {
	t := currentTick(j, date, ticks)
	state, on := due(j, date)
	part := "anytime"
	if j.DayPart >= 0 && j.DayPart < len(dayParts) {
		part = dayParts[j.DayPart]
	}
	item := wire.ChoreItem{
		ID: j.ID, Title: j.Title, Note: j.Note, Cadence: j.Cadence, Stars: j.Stars, DayPart: part,
		SortOrder: j.SortOrder, Due: state, DueOn: dayPtr(on), IsDone: t != nil,
	}
	if t != nil {
		item.DoneOn = dayPtr(&t.TickedOn)
		item.TickID = &t.ID
		item.CreditID = &t.PersonID
	}
	if j.Cadence == "daily" {
		monday := date.Monday()
		item.WeekDone = make([]bool, 7)
		for i := range item.WeekDone {
			item.WeekDone[i] = currentTick(j, monday.AddDays(i), ticks) != nil
		}
	}
	return item
}

func dayPtr(d *dates.Date) *string {
	if d == nil {
		return nil
	}
	s := d.String()
	return &s
}

// window is the days of ticks a screen for date needs: its week and its
// month's first day, so every job's period is in it.
func window(date dates.Date) (from, to dates.Date) {
	from = date.Monday()
	if m := date.MonthStart(); m.Before(from) {
		from = m
	}
	return from, date.Monday().AddDays(6)
}

// count is a person's jobs in a week.
type count struct{ done, due int }

// weekCounts counts each person's daily and weekly jobs for the week of
// monday, up to and including through: a daily job counts once a day, a
// weekly job once. A day a job is excused does not count, and one handed over
// counts for the stand-in; a weekly job is judged on through, or counts for whoever ticked it. A monthly job
// is not part of the week's number.
func weekCounts(jobs []job, ticks []tick, trips away, monday, through dates.Date) map[int64]*count {
	out := map[int64]*count{}
	for i := range jobs {
		j := &jobs[i]
		if j.PersonID == nil || j.Cadence != "daily" && j.Cadence != "weekly" {
			continue
		}
		tally := func(day dates.Date) {
			d := trips.dutyOf(j, day)
			if d.excused {
				return
			}
			c := out[d.who]
			if c == nil {
				c = &count{}
				out[d.who] = c
			}
			c.due++
			if currentTick(j, day, ticks) != nil {
				c.done++
			}
		}
		if j.Cadence == "weekly" {
			// A weekly job done this week counts for whoever got its stars,
			// the stand-in when a trip that has ended since handed it over.
			if t := currentTick(j, through, ticks); t != nil {
				c := out[t.PersonID]
				if c == nil {
					c = &count{}
					out[t.PersonID] = c
				}
				c.due++
				c.done++
				continue
			}
			tally(through)
			continue
		}
		for day := monday; !day.After(through); day = day.AddDays(1) {
			tally(day)
		}
	}
	return out
}

// fallsOn says whether job j is due on day, for the plan: a daily job every
// day, a weekly one on its due weekday (Sunday when it has none), a monthly
// one on the last day of the month and a one-off on the day it is due. A
// one-off with no day is on no day.
func fallsOn(j *job, day dates.Date) bool {
	switch j.Cadence {
	case "weekly":
		want := 7
		if j.DueWeekday != nil {
			want = *j.DueWeekday
		}
		return day.Weekday() == want
	case "monthly":
		return day == day.MonthEnd()
	case "once":
		return j.DueOn != nil && *j.DueOn == day
	default:
		return true
	}
}
