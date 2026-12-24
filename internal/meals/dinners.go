package meals

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// DinnerIng is a sample ingredient: Milli is its quantity in thousandths, 0
// for none.
type DinnerIng struct {
	Name  string
	Milli int64
	Unit  string
}

// DinnerStep is a sample step and the ingredients it uses, by place.
type DinnerStep struct {
	Text string
	Uses []int
}

// Dinner is a sample dinner. The dev seed saves them, and the stand-in Mealie
// (internal/mock/mealie) serves the same ones in Mealie's shape, so the two
// cannot drift: both build from this and the sync's own mapping.
type Dinner struct {
	Title                      string
	Cook                       string
	Servings, PrepMin, CookMin int
	Note                       string
	Ings                       []DinnerIng
	Steps                      []DinnerStep
	// prep is ours, never in Mealie: the seed writes it.
	prep []prepStep
}

// SampleUpdatedAt is when the sample dinners were last changed, as Mealie
// writes a time.
const SampleUpdatedAt = "2026-12-01T09:00:00.000000"

// Dinners are the six sample dinners.
func Dinners() []Dinner { return append([]Dinner(nil), dinners...) }

// DinnerID is the sample dinner's id in Mealie, made up.
func DinnerID(n int) string { return fmt.Sprintf("6d1e0000-0000-4000-8000-%012d", n+1) }

// DinnerSlug is the sample dinner's slug.
func DinnerSlug(d *Dinner) string {
	return strings.Trim(strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return r
		case r >= 'A' && r <= 'Z':
			return r + 32
		}
		return '-'
	}, d.Title), "-")
}

// mealie is the dinner as Mealie sends a recipe.
func (d *Dinner) mealie(n int) mealieRecipe {
	servings := float64(d.Servings)
	m := mealieRecipe{
		ID: DinnerID(n), Slug: DinnerSlug(d), Name: d.Title, Servings: &servings,
		PrepTime: fmt.Sprintf("PT%dM", d.PrepMin), PerformTime: fmt.Sprintf("PT%dM", d.CookMin),
		UpdatedAt: SampleUpdatedAt,
	}
	if t := SampleImageToken(n); t != "" {
		m.Image = &t
	}
	refs := make([]refID, len(d.Ings))
	for i, g := range d.Ings {
		refs[i] = refID(fmt.Sprintf("%s-i%d", m.ID, i))
		row := mealieIngredient{
			Food: &named{Name: g.Name}, ReferenceID: string(refs[i]),
			OriginalText: strings.TrimSpace(fmt.Sprintf("%s %s %s", amount(g.Milli), g.Unit, strings.ToLower(g.Name))),
		}
		if g.Unit != "" {
			row.Unit = &named{Name: g.Unit}
		}
		if g.Milli > 0 {
			q := float64(g.Milli) / 1000
			row.Quantity = &q
		}
		m.Ingredients = append(m.Ingredients, row)
	}
	for _, st := range d.Steps {
		step := mealieStep{Text: st.Text}
		for _, u := range st.Uses {
			step.Refs = append(step.Refs, refs[u])
		}
		m.Instructions = append(m.Instructions, step)
	}
	return m
}

// amount writes a sample quantity as a person would: "1.5", "2", or nothing.
func amount(milli int64) string {
	if milli <= 0 {
		return ""
	}
	return amountText(quantity.Quantity(milli))
}

// SampleJSON is the n-th sample dinner as Mealie's recipe answer.
func SampleJSON(n int) ([]byte, error) {
	d := dinners[n]
	raw, err := json.Marshal(d.mealie(n))
	if err != nil {
		return nil, fmt.Errorf("meals: sample dinner %d: %w", n, err)
	}
	return raw, nil
}

// dinners are six generic dinners.
var dinners = []Dinner{
	{
		Title: "Sheet pan chicken and peppers", Cook: "Alex", Servings: 4, PrepMin: 15, CookMin: 35,
		Ings: []DinnerIng{
			{"Chicken thighs", 1500, "lb"},
			{"Bell peppers", 3000, ""},
			{"Red onion", 1000, ""},
			{"Olive oil", 2000, "tbsp"},
			{"Smoked paprika", 1000, "tsp"},
			{"Salt", 0, ""},
		},
		Steps: []DinnerStep{
			{"Heat the oven to 425 degrees.", nil},
			{"Slice the peppers and onion and toss with the oil, paprika and salt.", []int{1, 2, 3, 4, 5}},
			{"Lay the chicken on top and roast for 35 minutes.", []int{0}},
		},
		prep: []prepStep{{Text: "Thaw the chicken in the fridge", DaysBefore: 1}},
	},
	{
		Title: "Spaghetti and meatballs", Cook: "Jo", Servings: 6, PrepMin: 20, CookMin: 40,
		Ings: []DinnerIng{
			{"Spaghetti", 1000, "lb"},
			{"Ground beef", 1000, "lb"},
			{"Bread crumbs", 500, "cup"},
			{"Egg", 1000, ""},
			{"Tomato sauce", 24000, "oz"},
			{"Parmesan", 500, "cup"},
		},
		Steps: []DinnerStep{
			{"Mix the beef, bread crumbs and egg and roll into balls.", []int{1, 2, 3}},
			{"Brown the meatballs, then simmer them in the sauce for 20 minutes.", []int{4}},
			{"Boil the spaghetti and serve with the sauce and parmesan.", []int{0, 5}},
		},
		prep: []prepStep{{Text: "Take the beef out of the freezer", DaysBefore: 1}},
	},
	{
		Title: "Black bean tacos", Cook: "Fi", Servings: 4, PrepMin: 10, CookMin: 15,
		Ings: []DinnerIng{
			{"Black beans", 2000, "can"},
			{"Tortillas", 8000, ""},
			{"Cheddar", 1000, "cup"},
			{"Lettuce", 1000, "head"},
			{"Cumin", 1000, "tsp"},
			{"Salsa", 1000, "jar"},
		},
		Steps: []DinnerStep{
			{"Warm the beans with the cumin.", []int{0, 4}},
			{"Warm the tortillas.", []int{1}},
			{"Fill with beans, cheese, lettuce and salsa.", []int{0, 2, 3, 5}},
		},
	},
	{
		Title: "Vegetable fried rice", Servings: 4, PrepMin: 15, CookMin: 15,
		Ings: []DinnerIng{
			{"Cooked rice", 4000, "cup"},
			{"Frozen peas and carrots", 2000, "cup"},
			{"Egg", 3000, ""},
			{"Soy sauce", 3000, "tbsp"},
			{"Green onions", 4000, ""},
			{"Sesame oil", 1000, "tbsp"},
		},
		Steps: []DinnerStep{
			{"Scramble the eggs in a hot pan and set them aside.", []int{2}},
			{"Fry the vegetables in the oil, then add the rice and soy sauce.", []int{0, 1, 3, 5}},
			{"Stir in the eggs and green onions.", []int{2, 4}},
		},
		prep: []prepStep{{Text: "Cook the rice and chill it", DaysBefore: 1}},
	},
	{
		Title: "Slow cooker chili", Cook: "Alex", Servings: 8, PrepMin: 20, CookMin: 360,
		Ings: []DinnerIng{
			{"Ground turkey", 2000, "lb"},
			{"Kidney beans", 2000, "can"},
			{"Diced tomatoes", 2000, "can"},
			{"Onion", 1000, ""},
			{"Chili powder", 3000, "tbsp"},
			{"Salt", 0, ""},
		},
		Steps: []DinnerStep{
			{"Brown the turkey with the onion.", []int{0, 3}},
			{"Put everything in the slow cooker.", []int{1, 2, 4, 5}},
			{"Cook on low for 6 hours.", nil},
		},
		prep: []prepStep{{Text: "Start the slow cooker", DaysBefore: 0, AtTime: new("11:00")}},
	},
	{
		Title: "Baked salmon with broccoli", Cook: "Jo", Servings: 4, PrepMin: 10, CookMin: 20,
		Ings: []DinnerIng{
			{"Salmon fillets", 4000, ""},
			{"Broccoli", 2000, "head"},
			{"Lemon", 1000, ""},
			{"Olive oil", 2000, "tbsp"},
			{"Garlic", 2000, "clove"},
		},
		Steps: []DinnerStep{
			{"Heat the oven to 400 degrees.", nil},
			{"Toss the broccoli with the oil and garlic.", []int{1, 3, 4}},
			{"Lay the salmon beside it, squeeze the lemon over and bake for 15 minutes.", []int{0, 2}},
		},
	},
}
