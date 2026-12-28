package repeat

import (
	"fmt"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// Every word a rule is said in, in one place. The labels are a draft the
// screens may reword; change them here and nowhere else.
const (
	sayEveryDay         = "Every day"
	sayEveryWeekday     = "Every weekday"
	sayEveryN           = "Every %d %s"     // "Every 3 days"
	sayEveryOne         = "Every %s"        // "Every week"
	sayAnyDay           = "%s, any day"     // "Every week, any day"
	sayOnDays           = "%s on %s"        // "Every week on Thu"
	sayMonthly          = "Monthly"         // "Monthly on the 15th"
	sayOnTheDate        = "%s on the %s"    // "Monthly on the 15th"
	sayOnTheWeekday     = "%s on the %s %s" // "Monthly on the third Monday"
	sayEveryYear        = "%s on %s"        // "Every year on Mar 10"
	sayUntil            = "%s, until %s"    // ", until Jun 30"
	sayTimes            = "%s, %d times"    // ", 10 times"
	sayDaysJoin         = ", "
	sayDay, sayDays     = "day", "days"
	sayWeek, sayWeeks   = "week", "weeks"
	sayMonth, sayMonths = "month", "months"
	sayYear, sayYears   = "year", "years"
	sayThisOne          = "This %s"     // "This week"
	sayTheseN           = "These %d %s" // "These 2 weeks"
)

// The sentences Valid answers with, one for each refusal.
const (
	sayEvery             = "Repeat every day, week, month or year."
	sayInterval          = "Repeat every 1 to 99 days, weeks, months or years."
	sayWeekdays          = "Weekdays are Monday to Sunday."
	sayWeekdaysOffWeek   = "Only a weekly repeat takes weekdays."
	sayMonthOnly         = "Only a monthly repeat takes a day of the month."
	sayMonthDay          = "A day of the month is 1 to 31."
	sayDayOrNth          = "Pick a date or a weekday of the month, not both."
	sayNth               = "Pick the first, second, third, fourth or last weekday."
	sayNthWithoutWeekday = "Say which weekday of the month."
	sayWeekday           = "A weekday is 1, Monday, to 7, Sunday."
	sayWeekdayWithoutNth = "Say the first, second, third, fourth or last of that weekday."
	sayEndsOrCount       = "End on a day or after a number of times, not both."
	sayCount             = "A repeat ends after 2 to 730 times."
	sayEndsBeforeStart   = "A repeat cannot end before it starts."
)

// weekdayShort and weekdayLong are the ISO weekdays' names, Monday at 1.
var (
	weekdayShort = [8]string{"", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	weekdayLong  = [8]string{"", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	nthWord      = map[int]string{1: "first", 2: "second", 3: "third", 4: "fourth", Last: "last"}
	unitWords    = map[Every][2]string{
		Day: {sayDay, sayDays}, Week: {sayWeek, sayWeeks}, Month: {sayMonth, sayMonths}, Year: {sayYear, sayYears},
	}
	// stretchAnyDay is how Stretch says an any-day rule, per unit. A week
	// says nothing more, as the tile has always said it ("This week");
	// sayAnyDay there would say "This week, any day".
	// A year rule always falls on a date, so it is never any day.
	stretchAnyDay = map[Every]string{Week: "%s", Month: sayAnyDay}
)

// StretchName is the stretch of time a time of the rule is due in, said
// from inside it and alone: "This week", "These 3 months", "This year". It
// is empty for a rule of days, which is due on its day and not in a stretch.
func (r *Rule) StretchName() string {
	if r.Every == Day {
		return ""
	}
	units := unitWords[r.Every]
	if r.Interval > 1 {
		return fmt.Sprintf(sayTheseN, r.Interval, units[1])
	}
	return fmt.Sprintf(sayThisOne, units[0])
}

// Stretch is StretchName, followed for a rule with no day by what its unit
// says of that: "This month, any day", but "This week" as the tile always
// has. It is empty exactly when StretchName is.
func (r *Rule) Stretch() string {
	name := r.StretchName()
	if name == "" || !r.AnyDay() {
		return name
	}
	return fmt.Sprintf(stretchAnyDay[r.Every], name)
}

// Label is the rule in words: "Every 2 weeks on Mon, Wed", "Monthly on the
// third Monday", "Every week, any day, until Jun 30". startsOn names a
// yearly rule's day and whether an end needs its year.
func (r *Rule) Label(startsOn dates.Date) string {
	label := r.every()
	switch {
	case r.Every == Day && r.Interval <= 1:
		label = sayEveryDay
	case r.Every == Week && r.Interval <= 1 && r.Weekdays == dates.WorkWeek:
		label = sayEveryWeekday
	case r.AnyDay():
		label = fmt.Sprintf(sayAnyDay, label)
	case r.Every == Week:
		names := make([]string, 0, 7)
		for _, iso := range r.Weekdays.Days() {
			names = append(names, weekdayShort[iso])
		}
		label = fmt.Sprintf(sayOnDays, label, strings.Join(names, sayDaysJoin))
	case r.Every == Month && r.Interval <= 1:
		label = r.onTheMonth(sayMonthly)
	case r.Every == Month:
		label = r.onTheMonth(label)
	case r.Every == Year:
		label = fmt.Sprintf(sayEveryYear, label, startsOn.Short())
	}
	switch {
	case !r.EndsOn.IsZero() && r.EndsOn.Year != startsOn.Year:
		label = fmt.Sprintf(sayUntil, label, r.EndsOn.Full())
	case !r.EndsOn.IsZero():
		label = fmt.Sprintf(sayUntil, label, r.EndsOn.Short())
	case r.Count > 0:
		label = fmt.Sprintf(sayTimes, label, r.Count)
	}
	return label
}

// every is "Every week" or "Every 2 weeks".
func (r *Rule) every() string {
	words := unitWords[r.Every]
	if r.Interval <= 1 {
		return fmt.Sprintf(sayEveryOne, words[0])
	}
	return fmt.Sprintf(sayEveryN, r.Interval, words[1])
}

// onTheMonth is lead followed by the month's day: "on the 15th", "on the
// last Friday".
func (r *Rule) onTheMonth(lead string) string {
	if r.Nth != 0 && r.Weekday >= 1 && r.Weekday <= 7 {
		return fmt.Sprintf(sayOnTheWeekday, lead, nthWord[r.Nth], weekdayLong[r.Weekday])
	}
	return fmt.Sprintf(sayOnTheDate, lead, ordinal(r.MonthDay))
}

// ordinal is "1st", "2nd", "3rd", "11th", "22nd".
func ordinal(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return fmt.Sprintf("%d%s", n, suffix)
}
