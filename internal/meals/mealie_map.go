package meals

import (
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// The parts of Mealie's recipe that the sync reads (Mealie v3). Everything
// else it sends is ignored.
type mealieRecipe struct {
	ID           string             `json:"id"`
	Slug         string             `json:"slug"`
	Name         string             `json:"name"`
	Description  string             `json:"description"`
	Servings     *float64           `json:"recipeServings"`
	PrepTime     string             `json:"prepTime"`
	PerformTime  string             `json:"performTime"`
	OrgURL       string             `json:"orgURL"`
	UpdatedAt    string             `json:"updatedAt"`
	Image        *string            `json:"image"`
	Ingredients  []mealieIngredient `json:"recipeIngredient"`
	Instructions []mealieStep       `json:"recipeInstructions"`
}

type mealieIngredient struct {
	Quantity     *float64 `json:"quantity"`
	Unit         *named   `json:"unit"`
	Food         *named   `json:"food"`
	Note         string   `json:"note"`
	Display      string   `json:"display"`
	OriginalText string   `json:"originalText"`
	ReferenceID  string   `json:"referenceId"`
}

type named struct {
	Name string `json:"name"`
}

type mealieStep struct {
	Summary string  `json:"summary"`
	Text    string  `json:"text"`
	Refs    []refID `json:"ingredientReferences"`
}

// refID is a link from a step to an ingredient: Mealie sends an object with
// the ingredient's referenceId, and a plain id is taken too.
type refID string

// UnmarshalJSON reads either form.
func (r *refID) UnmarshalJSON(raw []byte) error {
	var obj struct {
		ReferenceID string `json:"referenceId"`
	}
	if json.Unmarshal(raw, &obj) == nil && obj.ReferenceID != "" {
		*r = refID(obj.ReferenceID)
		return nil
	}
	var plain string
	if json.Unmarshal(raw, &plain) == nil {
		*r = refID(plain)
	}
	return nil
}

// toSource maps a Mealie recipe to what Upsert takes.
//
//   - servings: recipeServings rounded up, at least 1; none when absent, 0 or
//     not a number (a real "serves 1" is told apart from not known);
//   - times: minutes, from ISO 8601 or plain text, 0 when it cannot be read;
//   - an ingredient's name is its food, else its note, else nothing; its
//     quantity only when Mealie parsed one above 0, in thousandths rounded
//     to the nearest (halves up); a row with no words at all is left out;
//   - a step's text, and its uses only where Mealie links the ingredient by
//     its reference id: an id that matches no ingredient is dropped, and
//     nothing is guessed from the words;
//   - a line Mealie never parsed (no food, no unit, no quantity) is read by
//     parseLine into amount, unit, name and note, or kept as written when it
//     is not sure; the text is kept either way;
//   - section titles are not read.
//
// Words longer than the tables hold are cut: one long step does not lose the
// recipe. Counts are not cut; Upsert refuses a recipe over them.
func toSource(m *mealieRecipe, updated *time.Time) SourceRecipe {
	out := SourceRecipe{
		SourceID: m.ID, Slug: outside.Clip(m.Slug, 200), UpdatedAt: updated,
		Title: outside.Clip(strings.TrimSpace(m.Name), 120), Description: outside.Clip(strings.TrimSpace(m.Description), 2000),
		ImageToken: imageTokenOf(m.Image),
		Servings:   servingsOf(m.Servings), PrepMin: minutesOf(m.PrepTime), CookMin: minutesOf(m.PerformTime),
	}
	if u := strings.TrimSpace(m.OrgURL); len(u) <= 500 && (strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")) {
		out.URL = u
	}
	at := map[string]int{}
	for i := range m.Ingredients {
		g := &m.Ingredients[i]
		ing := SourceIngredient{Note: outside.Clip(strings.TrimSpace(g.Note), 120)}
		if g.Food != nil {
			ing.Name = strings.TrimSpace(g.Food.Name)
		}
		if ing.Name == "" && len([]rune(ing.Note)) <= 80 {
			ing.Name, ing.Note = ing.Note, ""
		}
		ing.Name = outside.Clip(ing.Name, 80)
		if g.Unit != nil {
			ing.Unit = outside.Clip(strings.TrimSpace(g.Unit.Name), 20)
		}
		text := strings.TrimSpace(g.OriginalText)
		if text == "" {
			text = strings.TrimSpace(g.Display)
		}
		ing.Text = outside.Clip(text, 300)
		ing.Quantity = milliOf(g.Quantity)
		if g.Food == nil && g.Unit == nil && ing.Quantity == nil {
			readLine(&ing)
		}
		if ing.Name == "" && ing.Text == "" {
			continue
		}
		if g.ReferenceID != "" {
			at[g.ReferenceID] = len(out.Ingredients)
		}
		out.Ingredients = append(out.Ingredients, ing)
	}
	for i := range m.Instructions {
		st := &m.Instructions[i]
		text := strings.TrimSpace(st.Text)
		if text == "" {
			text = strings.TrimSpace(st.Summary)
		}
		if text == "" {
			continue
		}
		step := SourceStep{Text: outside.Clip(text, 500)}
		for _, ref := range st.Refs {
			if n, ok := at[string(ref)]; ok {
				step.Uses = append(step.Uses, n)
			}
		}
		out.Steps = append(out.Steps, step)
	}
	return out
}

// servingsOf rounds up, to at least 1. Nil when Mealie gives none, which it
// does as 0 or nothing.
func servingsOf(p *float64) *int {
	if p == nil || math.IsNaN(*p) || *p <= 0 {
		return nil
	}
	v := *p
	if v <= 1 {
		return kit.Ptr(1)
	}
	if v > 1000 {
		return kit.Ptr(1000) // past the table's limit, so the recipe is refused and named
	}
	return kit.Ptr(int(math.Ceil(v - 1e-9)))
}

// milliOf is a parsed quantity in thousandths, rounded to the nearest with
// halves going up; nil for none, and for one that rounds to nothing.
func milliOf(v *float64) *quantity.Quantity {
	if v == nil || math.IsNaN(*v) || *v <= 0 {
		return nil
	}
	if *v > 1e9 {
		q := quantity.Quantity(math.MaxInt64 / 2) // refused by Upsert as too large
		return &q
	}
	n := int64(math.Floor(*v*float64(quantity.Scale) + 0.5))
	if n <= 0 {
		return nil
	}
	q := quantity.Quantity(n)
	return &q
}

var (
	isoDuration = regexp.MustCompile(`^P(?:(\d+(?:\.\d+)?)D)?(?:T(?:(\d+(?:\.\d+)?)H)?(?:(\d+(?:\.\d+)?)M)?(?:(\d+(?:\.\d+)?)S)?)?$`)
	textPart    = regexp.MustCompile(`(\d+(?:[.,]\d+)?)\s*(days?|d|hours?|hrs?|h|minutes?|mins?|m|seconds?|secs?|s)`)
	bareNumber  = regexp.MustCompile(`^\d+(?:\.\d+)?$`)
)

// minutesOf reads a time Mealie keeps as free text: an ISO 8601 duration
// ("PT1H30M") or words ("15 minutes", "1 hr 30 min", "1.5 hours"). A bare
// number is minutes. Anything else is 0. A time past a day is cut to a day,
// which is all the table holds.
func minutesOf(s string) int {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 0
	}
	var seconds float64
	num := func(t string) float64 {
		v, _ := strconv.ParseFloat(strings.Replace(t, ",", ".", 1), 64)
		return v
	}
	switch up := strings.ToUpper(s); {
	case strings.HasPrefix(up, "P"):
		m := isoDuration.FindStringSubmatch(up)
		if m == nil {
			return 0
		}
		seconds = num(m[1])*86400 + num(m[2])*3600 + num(m[3])*60 + num(m[4])
	case bareNumber.MatchString(s):
		seconds = num(s) * 60
	default:
		parts := textPart.FindAllStringSubmatch(s, -1)
		for _, p := range parts {
			v := num(p[1])
			switch p[2][0] {
			case 'd':
				seconds += v * 86400
			case 'h':
				seconds += v * 3600
			case 'm':
				seconds += v * 60
			default:
				seconds += v
			}
		}
	}
	return min(int(math.Ceil(seconds/60-1e-9)), 1440)
}

// mealieTime reads Mealie's timestamps, which come with or without a zone
// (without is UTC).
func mealieTime(s string) *time.Time {
	s = strings.TrimSpace(s)
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02 15:04:05.999999999", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, time.UTC); err == nil {
			t = t.UTC().Truncate(time.Microsecond)
			return &t
		}
	}
	return nil
}

// readLine fills an ingredient Mealie never parsed from its own words. The
// line is the original text, else the display, else the note; a line
// parseLine is not sure of is left exactly as it came.
func readLine(ing *SourceIngredient) {
	text := ing.Text
	if text == "" {
		text = ing.Note
	}
	l, ok := parseLine(text)
	if !ok {
		return
	}
	q := l.Quantity
	ing.Quantity = &q
	ing.Unit = l.Unit
	ing.Name = outside.Clip(l.Name, 80)
	ing.Note = outside.Clip(l.Note, 120)
	if ing.Text == "" {
		ing.Text = outside.Clip(text, 300)
	}
}
