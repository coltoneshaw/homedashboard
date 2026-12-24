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
	christmas := run{Theme: "christmas", FromMonth: 12, FromDay: 1, ToMonth: 1, ToDay: 1}
	gone := run{Theme: "retired", FromMonth: 1, FromDay: 1, ToMonth: 12, ToDay: 31}
	ours := run{Theme: "custom-1", FromMonth: 12, FromDay: 20, ToMonth: 12, ToDay: 31}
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
