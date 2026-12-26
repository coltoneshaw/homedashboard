package themes

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

var presetKey = regexp.MustCompile(`(?m)^  key: '([a-z][a-z0-9-]*)',$`)

// The server names the themes and the design system draws them. A key only
// one side knows is a theme a parent can pick and the wall cannot draw, or
// one the wall can draw and nobody can pick.
func TestTheKeysMatchTheDesignSystem(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile("../../web/src/shared/ds/theme/presets.ts")
	if err != nil {
		t.Fatal(err)
	}
	found := presetKey.FindAllSubmatch(src, -1)
	drawn := make([]string, 0, len(found))
	for _, m := range found {
		drawn = append(drawn, string(m[1]))
	}
	if !slices.Equal(drawn, Keys) {
		t.Fatalf("the design system draws %v, the server names %v", drawn, Keys)
	}
	if Keys[0] != Everyday {
		t.Fatalf("the first theme is %q, want Everyday", Keys[0])
	}
	// A custom theme's key is custom-<id>, so no preset may look like one.
	for _, key := range Keys {
		if strings.HasPrefix(key, "custom-") {
			t.Errorf("preset %q has a custom theme's key", key)
		}
	}
}

func TestActive(t *testing.T) {
	t.Parallel()
	christmas := run{Kind: byDates, Theme: "christmas", FromMonth: 12, FromDay: 1, ToMonth: 1, ToDay: 1}
	gone := run{Kind: byDates, Theme: "retired", FromMonth: 1, FromDay: 1, ToMonth: 12, ToDay: 31}
	ours := run{Kind: byDates, Theme: "custom-1", FromMonth: 12, FromDay: 20, ToMonth: 12, ToDay: 31}
	keys := []string{Everyday, "christmas", "custom-1"}
	boxingDay := dates.New(2026, 12, 26)
	for _, c := range []struct {
		name  string
		day   dates.Date
		shown string
		runs  []run
		want  string
	}{
		{"nothing set", boxingDay, "", nil, Everyday},
		{"in a run", boxingDay, "", []run{christmas}, "christmas"},
		{"outside it", dates.New(2026, 6, 1), "", []run{christmas}, Everyday},
		{"a pick beats the dates", boxingDay, Everyday, []run{christmas}, Everyday},
		{"a pick this build cannot draw is passed over", boxingDay, "retired", []run{christmas}, "christmas"},
		{"so is a run for one", boxingDay, "", []run{gone}, Everyday},
		{"a custom theme can be picked", boxingDay, "custom-1", []run{christmas}, "custom-1"},
		{"and can run by date", boxingDay, "", []run{ours, christmas}, "custom-1"},
		{"a deleted one is passed over", boxingDay, "custom-2", nil, Everyday},
	} {
		if got := active(c.day, c.shown, c.runs, keys); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func TestEasterSunday(t *testing.T) {
	t.Parallel()
	for _, want := range []dates.Date{
		dates.New(2025, 4, 20), dates.New(2026, 4, 5), dates.New(2027, 3, 28), dates.New(2028, 4, 16),
		dates.New(2029, 4, 1), dates.New(2030, 4, 21), dates.New(2031, 4, 13), dates.New(2032, 3, 28),
		dates.New(2033, 4, 17), dates.New(2034, 4, 9), dates.New(2035, 3, 25), dates.New(2038, 4, 25),
		dates.New(2285, 3, 22),
	} {
		if got := easterSunday(want.Year); got != want {
			t.Errorf("Easter %d: %v, want %v", want.Year, got, want)
		}
	}
}

func TestTheSeededRuns(t *testing.T) {
	t.Parallel()
	// The order listRuns reads them in.
	runs := slices.Clone(seededRuns)
	slices.SortFunc(runs, func(a, b run) int { return strings.Compare(a.Theme, b.Theme) })
	for _, c := range []struct {
		name string
		day  dates.Date
		want string
	}{
		{"Christmas before New Year's", dates.New(2026, 12, 29), "christmas"},
		{"New Year's takes the end of Christmas", dates.New(2026, 12, 30), "newyear"},
		{"the last night of the year", dates.New(2026, 12, 31), "newyear"},
		{"across the year end", dates.New(2027, 1, 1), "newyear"},
		{"the last day of New Year's", dates.New(2027, 1, 2), "newyear"},
		{"the day after", dates.New(2027, 1, 3), Everyday},
		{"before Valentine's", dates.New(2027, 2, 6), Everyday},
		{"Valentine's begins", dates.New(2027, 2, 7), "valentines"},
		{"Valentine's day", dates.New(2027, 2, 14), "valentines"},
		{"before Easter week", dates.New(2027, 3, 20), Everyday},
		{"the week before Easter", dates.New(2027, 3, 21), "easter"},
		{"Easter Monday", dates.New(2027, 3, 29), "easter"},
		{"after Easter", dates.New(2027, 3, 30), Everyday},
		{"last year's Easter is not this year's", dates.New(2028, 3, 28), Everyday},
		{"Easter moves", dates.New(2028, 4, 16), "easter"},
		{"Halloween", dates.New(2027, 10, 24), "halloween"},
		{"after Halloween", dates.New(2027, 11, 1), Everyday},
		{"Thanksgiving begins", dates.New(2027, 11, 20), "thanksgiving"},
		{"Thanksgiving ends", dates.New(2027, 11, 27), "thanksgiving"},
		{"December", dates.New(2027, 12, 1), "christmas"},
	} {
		if got := active(c.day, "", runs, Keys); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}
