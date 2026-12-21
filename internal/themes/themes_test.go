package themes

import (
	"os"
	"regexp"
	"slices"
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
}

func TestSeededRunsAreForThemesTheWallCanDraw(t *testing.T) {
	t.Parallel()
	for _, r := range seeded {
		if !slices.Contains(Keys, r.Theme) {
			t.Errorf("seeded run for %q, which is not a theme", r.Theme)
		}
	}
}

func TestActiveByDate(t *testing.T) {
	t.Parallel()
	runs := seeded
	for _, c := range []struct {
		name string
		day  dates.Date
		want string
	}{
		{"valentines first day", dates.New(2026, 2, 7), "valentines"},
		{"valentines last day", dates.New(2026, 2, 14), "valentines"},
		{"day after", dates.New(2026, 2, 15), Everyday},
		{"halloween", dates.New(2026, 10, 31), "halloween"},
		{"new year's day is still christmas", dates.New(2027, 1, 1), "christmas"},
		{"easter has no run", dates.New(2026, 4, 5), Everyday},
	} {
		if got := active(c.day, "", runs); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
	if got := active(dates.New(2026, 6, 1), "easter", runs); got != "easter" {
		t.Errorf("a shown theme with no run: %s, want easter", got)
	}
}

func TestActive(t *testing.T) {
	t.Parallel()
	christmas := run{Theme: "christmas", FromMonth: 12, FromDay: 1, ToMonth: 1, ToDay: 1}
	gone := run{Theme: "retired", FromMonth: 1, FromDay: 1, ToMonth: 12, ToDay: 31}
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
	} {
		if got := active(c.day, c.shown, c.runs); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}
