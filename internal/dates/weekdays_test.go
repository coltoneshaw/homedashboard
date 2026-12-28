package dates

import (
	"slices"
	"testing"
)

func TestWeekdays(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		set   Weekdays
		days  []int
		valid bool
	}{
		{"none", 0, nil, true},
		{"Monday and Wednesday", 1 | 4, []int{1, 3}, true},
		{"Sunday", 64, []int{7}, true},
		{"the work week", WorkWeek, []int{1, 2, 3, 4, 5}, true},
		{"every day", EveryWeekday, []int{1, 2, 3, 4, 5, 6, 7}, true},
		{"a bit past Sunday", 128 | 1, []int{1}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := c.set.Days(); !slices.Equal(got, c.days) {
				t.Errorf("Days() = %v, want %v", got, c.days)
			}
			if c.set.Count() != len(c.days) {
				t.Errorf("Count() = %d, want %d", c.set.Count(), len(c.days))
			}
			if c.set.Valid() != c.valid {
				t.Errorf("Valid() = %v, want %v", c.set.Valid(), c.valid)
			}
			for iso := 0; iso <= 8; iso++ {
				if c.set.Has(iso) != slices.Contains(c.days, iso) {
					t.Errorf("Has(%d) = %v", iso, c.set.Has(iso))
				}
			}
			if c.valid && WeekdaysOf(c.days...) != c.set {
				t.Errorf("WeekdaysOf(%v) = %d, want %d", c.days, WeekdaysOf(c.days...), c.set)
			}
		})
	}
	if WeekdaysOf(0, 8, -1) != 0 {
		t.Error("WeekdaysOf took a number that is not a weekday")
	}
}
