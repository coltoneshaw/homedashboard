package chores

import (
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/dates/repeat"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// lastDays is how many days at the end of a month a monthly job turns from
// "this month" to "today".
const lastDays = 7

// Cadence names, as the wire still says them: the nearest of the four.
const (
	cadenceDaily   = "daily"
	cadenceWeekly  = "weekly"
	cadenceMonthly = "monthly"
	cadenceOnce    = "once"
)

// cadenceOf is the nearest of the four old cadences to a job's rule: day is
// daily, week weekly, month and year monthly, no rule once.
func cadenceOf(r *repeat.Rule) string {
	if r == nil {
		return cadenceOnce
	}
	return cadenceOfEvery(&r.Every)
}

// cadenceOfEvery is cadenceOf for a rule's unit alone, nil for no rule.
func cadenceOfEvery(every *repeat.Every) string {
	if every == nil {
		return cadenceOnce
	}
	switch *every {
	case repeat.Day:
		return cadenceDaily
	case repeat.Week:
		return cadenceWeekly
	default:
		return cadenceMonthly
	}
}

// dueWeekdayOf is the weekday a weekly rule names first, nil for any other.
func dueWeekdayOf(r *repeat.Rule) *int {
	if r == nil || r.Every != repeat.Week {
		return nil
	}
	if days := r.Weekdays.Days(); len(days) > 0 {
		return &days[0]
	}
	return nil
}

// isEveryDay says whether a job falls on every day, with no day to name.
func isEveryDay(j *job) bool {
	return j.Rule != nil && j.Rule.Every == repeat.Day && j.Rule.Interval <= 1
}

// periodStart is the first day of the block a tick on date counts for: the
// day for a daily job, the Monday for a weekly one, the 1st for a monthly
// one. A one-off has no period of its own, so it is the day it is done.
func periodStart(j *job, date dates.Date) dates.Date {
	if j.Rule == nil {
		return date
	}
	from, _ := j.Rule.Block(anchorFor(j, date), date)
	return from
}

// occurrence is the time a job is up for on date: the latest of its block's
// days on or before date, else the block's first one still to come. A job
// due any day of its block is up for the block's last day. ok is false for a
// one-off, and for a block the rule has no day in (before it starts, after it
// ends).
func occurrence(j *job, date dates.Date) (dates.Date, bool) {
	if j.Rule == nil {
		return dates.Date{}, false
	}
	from, to := j.Rule.Block(anchorFor(j, date), date)
	days := j.Rule.DaysIn(anchorFor(j, date), from, to)
	var got dates.Date
	for _, d := range days {
		if d.After(date) {
			if got.IsZero() {
				got = d
			}
			break
		}
		got = d
	}
	return got, !got.IsZero()
}

// due says how pressing a job is on date, and the day it is due when it has
// one.
func due(j *job, date dates.Date) (string, *dates.Date) {
	switch {
	case j.Rule == nil:
		if j.DueOn == nil {
			return home.DueLater, nil
		}
		return byDay(*j.DueOn, date), j.DueOn
	case (isEveryDay(j) || j.Rule.AnyDay()) && j.Rule.Ended(anchorFor(j, date), date):
		// Ended: a daily or any-day rule past its count or its end is up
		// for nothing more.
		return home.DueLater, nil
	case isEveryDay(j):
		return home.DueToday, nil
	case j.Rule.AnyDay():
		_, to := j.Rule.Block(anchorFor(j, date), date)
		if j.Rule.Every == repeat.Week {
			if date == to {
				return home.DueToday, nil
			}
			return home.DueLater, nil
		}
		if date.After(to.AddDays(-lastDays)) {
			return home.DueToday, nil
		}
		return home.DueMonth, nil
	}
	day, ok := occurrence(j, date)
	if !ok {
		return home.DueLater, nil
	}
	return byDay(day, date), &day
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

// currentTick is the tick that makes a job done on date: the one for the
// time it is up for, or for a one-off the one it has.
func currentTick(j *job, date dates.Date, ticks []tick) *tick {
	if j.Rule == nil {
		for i := range ticks {
			if ticks[i].JobID == j.ID {
				return &ticks[i]
			}
		}
		return nil
	}
	day, ok := occurrence(j, date)
	if !ok {
		return nil
	}
	return tickFor(j, periodStart(j, date), day, ticks)
}

// tickFor is the job's tick for the time on day, in the block from period. A
// job that comes round once a block is matched by the block alone, so a tick
// stays when a parent moves its weekday.
func tickFor(j *job, period, day dates.Date, ticks []tick) *tick {
	once := !manyABlock(j.Rule)
	for i := range ticks {
		t := &ticks[i]
		if t.JobID == j.ID && t.PeriodStart == period && (once || t.OccursOn == day) {
			return t
		}
	}
	return nil
}

// manyABlock says whether a rule comes round more than once in a block: a
// week on two weekdays or more.
func manyABlock(r *repeat.Rule) bool {
	return r != nil && r.Every == repeat.Week && r.Weekdays.Count() > 1
}

// shows says whether a job belongs on a screen that covers from to to. A
// one-off that is done is gone from every day but the one it was done on.
func shows(j *job, t *tick, from, to dates.Date) bool {
	return j.Rule != nil || t == nil || t.TickedOn.Between(from, to)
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
		ID: j.ID, Title: j.Title, Note: j.Note, Cadence: cadenceOf(j.Rule), RepeatLabel: labelOf(j), Stars: j.Stars, DayPart: part,
		SortOrder: j.SortOrder, Due: state, DueOn: kit.DatePtr(on), IsDone: t != nil,
	}
	if j.Rule != nil {
		item.StretchLabel, item.StretchName = j.Rule.Stretch(), j.Rule.StretchName()
	}
	item.IsEveryDay = isEveryDay(j)
	if t != nil {
		item.DoneOn = kit.DatePtr(&t.TickedOn)
		item.TickID = &t.ID
		item.CreditID = &t.PersonID
	}
	if isEveryDay(j) {
		monday := date.Monday()
		item.WeekDone = make([]bool, 7)
		for i := range item.WeekDone {
			item.WeekDone[i] = currentTick(j, monday.AddDays(i), ticks) != nil
		}
	}
	return item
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

// weekCounts counts each person's day and week jobs for the week of monday,
// up to and including through: a day job counts once for each time it falls
// by then, a week job once for each time it falls in the week. A day a job is
// excused does not count, and one handed over counts for the stand-in; a week
// job is judged on through, or counts for whoever ticked it. Month and year
// jobs are not part of the week's number.
func weekCounts(jobs []job, ticks []tick, trips away, monday, through dates.Date) map[int64]*count {
	out := map[int64]*count{}
	add := func(who int64, done bool) {
		c := out[who]
		if c == nil {
			c = &count{}
			out[who] = c
		}
		c.due++
		if done {
			c.done++
		}
	}
	for i := range jobs {
		j := &jobs[i]
		if j.PersonID == nil || j.Rule == nil || j.Rule.Every != repeat.Day && j.Rule.Every != repeat.Week {
			continue
		}
		if j.Rule.Every == repeat.Week {
			for _, day := range j.Rule.DaysIn(anchorFor(j, monday), monday, monday.AddDays(6)) {
				// A week job done counts for whoever got its stars, the
				// stand-in when a trip that has ended since handed it over.
				if t := tickFor(j, periodStart(j, day), day, ticks); t != nil {
					add(t.PersonID, true)
					continue
				}
				if d := trips.dutyOf(j, through); !d.excused {
					add(d.who, false)
				}
			}
			continue
		}
		for _, day := range j.Rule.DaysIn(anchorFor(j, monday), monday, through) {
			d := trips.dutyOf(j, day)
			if d.excused {
				continue
			}
			add(d.who, currentTick(j, day, ticks) != nil)
		}
	}
	return out
}

// fallsOn says whether job j is due on day, for the Travel week: on each day
// its rule falls on, a job due any day of its week or month on the last day
// of it, and a one-off on the day it is due. A one-off with no day is on no
// day.
func fallsOn(j *job, day dates.Date) bool {
	if j.Rule == nil {
		return j.DueOn != nil && *j.DueOn == day
	}
	return len(j.Rule.DaysIn(anchorFor(j, day), day, day)) > 0
}

// labelOf is the job's rule in words, empty for a one-off.
func labelOf(j *job) string {
	if j.Rule == nil {
		return ""
	}
	return j.Rule.Label(j.StartsOn)
}

// anchorFor is the start a job's rule is read from for date: its own, or,
// for a date before a start that has come (job.Back), the same start moved
// back by whole repeats. So past weeks are drawn by the rule, and a parent
// may still mark a time from before the job was made, as with a cadence. A
// rule that ends after a count, or a month or year rule that starts after
// the 28th, is not moved: the count, or the day, would change.
func anchorFor(j *job, date dates.Date) dates.Date {
	s, r := j.StartsOn, j.Rule
	if !j.Back || !date.Before(s) || r.Count > 0 {
		return s
	}
	switch r.Every {
	case repeat.Day, repeat.Week:
		step := r.Interval
		if r.Every == repeat.Week {
			step *= 7
		}
		return s.AddDays(-step * ((s.Sub(date) + step - 1) / step))
	case repeat.Month, repeat.Year:
		if s.Day > 28 {
			return s
		}
		step := r.Interval
		if r.Every == repeat.Year {
			step *= 12
		}
		months := dates.MonthsBetween(date, s) + 1
		return dates.New(s.Year, s.Month-time.Month(step*((months+step-1)/step)), s.Day)
	}
	return s
}
