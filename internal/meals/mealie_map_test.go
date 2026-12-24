package meals

import (
	"encoding/json"
	"math"
	"slices"
	"testing"
)

func TestMinutesOf(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		in   string
		want int
	}{
		{"", 0},
		{"PT15M", 15},
		{"PT1H30M", 90},
		{"PT1H", 60},
		{"PT45S", 1},
		{"P0DT0H20M0S", 20},
		{"P1DT2H", 1440},
		{"P3D", 1440},
		{"PT2.5H", 150},
		{"P", 0},
		{"PTM", 0},
		{"15 minutes", 15},
		{"15 Minutes", 15},
		{"1 hr 30 min", 90},
		{"1h30m", 90},
		{"1.5 hours", 90},
		{"1,5 hours", 90},
		{"2 hours and 5 mins", 125},
		{"45", 45},
		{"about an hour", 0},
		{"overnight", 0},
		{"-5 minutes", 5},
		{"2 days", 1440},
	} {
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()
			if got := minutesOf(tc.in); got != tc.want {
				t.Errorf("minutesOf(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestMilliOf(t *testing.T) {
	t.Parallel()
	f := func(v float64) *float64 { return &v }
	for _, tc := range []struct {
		name string
		in   *float64
		want int64 // 0 for none
	}{
		{"absent", nil, 0},
		{"zero", f(0), 0},
		{"negative", f(-1), 0},
		{"whole", f(2), 2000},
		{"half", f(0.5), 500},
		{"third", f(1.0 / 3), 333},
		{"two thirds", f(2.0 / 3), 667},
		{"a half of a milli rounds up", f(0.0005), 1},
		{"under half a milli is nothing", f(0.0004), 0},
		{"1.0005 rounds up", f(1.0005), 1001},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := milliOf(tc.in)
			switch {
			case tc.want == 0 && got != nil:
				t.Errorf("got %d, want none", got.Reveal())
			case tc.want != 0 && (got == nil || got.Reveal() != tc.want):
				t.Errorf("got %v, want %d", got, tc.want)
			}
		})
	}
}

func TestServingsOf(t *testing.T) {
	t.Parallel()
	f := func(v float64) *float64 { return &v }
	for _, tc := range []struct {
		name string
		in   *float64
		want int // 0 is none
	}{
		{"absent", nil, 0},
		{"zero", f(0), 0},
		{"negative", f(-2), 0},
		{"not a number", f(math.NaN()), 0},
		{"one", f(1), 1},
		{"four", f(4), 4},
		{"rounded up", f(2.1), 3},
		{"half", f(0.5), 1},
		{"six and a bit", f(6.0000000001), 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := servingsOf(tc.in); got == nil && tc.want != 0 || got != nil && *got != tc.want {
				t.Errorf("got %v, want %d", got, tc.want)
			}
		})
	}
}

// What a step uses comes from the ingredient reference ids and from nothing
// else.
func TestToSourceMapsWhatAStepUses(t *testing.T) {
	t.Parallel()
	const recipe = `{
		"id": "r1", "slug": "soup", "name": " Soup ", "recipeServings": 2.5, "prepTime": "10 minutes", "performTime": "PT1H",
		"orgURL": "https://example.com/soup", "updatedAt": "2026-12-01T09:00:00",
		"recipeIngredient": [
			{"referenceId": "a", "quantity": 1.5, "unit": {"name": "cup"}, "food": {"name": "Rice"}, "note": "rinsed", "originalText": "1.5 cups rice, rinsed", "display": "x"},
			{"referenceId": "b", "quantity": 0, "food": {"name": "Salt"}, "display": "salt"},
			{"referenceId": "c", "note": "a handful of parsley", "originalText": ""},
			{"referenceId": "d", "title": "For the sauce"},
			{"referenceId": "e", "quantity": 3, "food": null, "unit": null, "note": "", "display": "3 eggs"}
		],
		"recipeInstructions": [
			{"text": "Wash the rice.", "ingredientReferences": [{"referenceId": "a"}]},
			{"text": "Season with salt and parsley and eggs.", "ingredientReferences": [{"referenceId": "b"}, {"referenceId": "c"}, {"referenceId": "e"}, {"referenceId": "zzz"}, {"referenceId": "a"}, {"referenceId": "a"}]},
			{"text": "Wash the rice again, naming a food but linking nothing."},
			{"text": "  ", "summary": "Rest."},
			{"text": "", "summary": ""}
		]
	}`
	var m mealieRecipe
	if err := json.Unmarshal([]byte(recipe), &m); err != nil {
		t.Fatal(err)
	}
	got := toSource(&m, mealieTime(m.UpdatedAt))
	if got.Title != "Soup" || got.Servings == nil || *got.Servings != 3 || got.PrepMin != 10 || got.CookMin != 60 || got.URL != "https://example.com/soup" || got.Slug != "soup" {
		t.Errorf("recipe = %+v", got)
	}
	type ing struct {
		name, text, unit, note string
		milli                  int64
	}
	ings := make([]ing, 0, len(got.Ingredients))
	for _, g := range got.Ingredients {
		row := ing{name: g.Name, text: g.Text, unit: g.Unit, note: g.Note}
		if g.Quantity != nil {
			row.milli = g.Quantity.Reveal()
		}
		ings = append(ings, row)
	}
	want := []ing{
		{"Rice", "1.5 cups rice, rinsed", "cup", "rinsed", 1500},
		{"Salt", "salt", "", "", 0},
		{"a handful of parsley", "", "", "", 0},
		{"", "3 eggs", "", "", 3000},
	}
	if !slices.Equal(ings, want) {
		t.Errorf("ingredients = %+v, want %+v", ings, want)
	}
	uses := make([][]int, 0, len(got.Steps))
	for _, st := range got.Steps {
		uses = append(uses, st.Uses)
	}
	wantUses := [][]int{{0}, {1, 2, 3, 0, 0}, nil, nil}
	if len(uses) != len(wantUses) {
		t.Fatalf("%d steps, want %d", len(uses), len(wantUses))
	}
	for i := range uses {
		if !slices.Equal(uses[i], wantUses[i]) {
			t.Errorf("step %d uses %v, want %v", i, uses[i], wantUses[i])
		}
	}
	if got.Steps[3].Text != "Rest." {
		t.Errorf("a step with only a summary says %q", got.Steps[3].Text)
	}
}

func TestEditURL(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ base, group, slug, want string }{
		{"", "home", "soup", ""},
		{"https://mealie.example.com", "home", "", ""},
		{"https://mealie.example.com", "", "soup", ""},
		{"https://mealie.example.com", "home", "soup", "https://mealie.example.com/g/home/r/soup/"},
		{"http://m:9000", "the shaws", "a b", "http://m:9000/g/the%20shaws/r/a%20b/"},
	} {
		if got := editURL(tc.base, tc.group, tc.slug); got != tc.want {
			t.Errorf("editURL(%q, %q, %q) = %q, want %q", tc.base, tc.group, tc.slug, got, tc.want)
		}
	}
	for in, want := range map[string]string{
		"https://m.example.com/": "https://m.example.com", "ftp://x": "", "https://u:p@x": "", "https://x?a=1": "", "nope": "", "": "",
		" http://x:80 ": "http://x:80",
	} {
		if got := publicBase(in); got != want {
			t.Errorf("publicBase(%q) = %q, want %q", in, got, want)
		}
	}
}
