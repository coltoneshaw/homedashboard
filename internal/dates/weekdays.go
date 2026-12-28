package dates

// Weekdays is a set of ISO weekdays as a bit mask: Monday 1, Tuesday 2,
// Wednesday 4 and so on to Sunday 64. Zero is no particular day.
type Weekdays uint8

// EveryWeekday is all seven days; WorkWeek is Monday to Friday.
const (
	EveryWeekday Weekdays = 1<<7 - 1
	WorkWeek     Weekdays = 1<<5 - 1
)

// WeekdaysOf is the set holding the given ISO weekdays (1 is Monday, 7 is
// Sunday). A number outside 1 to 7 adds nothing.
func WeekdaysOf(isoWeekdays ...int) Weekdays {
	var w Weekdays
	for _, iso := range isoWeekdays {
		if iso >= 1 && iso <= 7 {
			w |= 1 << (iso - 1)
		}
	}
	return w
}

// Has reports whether the ISO weekday (1 is Monday, 7 is Sunday) is in the set.
func (w Weekdays) Has(isoWeekday int) bool {
	return isoWeekday >= 1 && isoWeekday <= 7 && w&(1<<(isoWeekday-1)) != 0
}

// Count is how many weekdays are in the set.
func (w Weekdays) Count() int { return len(w.Days()) }

// Days is the ISO weekdays in the set, Monday first.
func (w Weekdays) Days() []int {
	var out []int
	for iso := 1; iso <= 7; iso++ {
		if w.Has(iso) {
			out = append(out, iso)
		}
	}
	return out
}

// Valid reports whether w holds nothing but weekdays.
func (w Weekdays) Valid() bool { return w&^EveryWeekday == 0 }
