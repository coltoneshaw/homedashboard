package wire

// MealRecipeSummary is a recipe as the list and the picker read it.
type MealRecipeSummary struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	// CookPersonID is who usually cooks it.
	CookPersonID *int64 `json:"cookPersonId,omitempty"`
	PrepMin      int    `json:"prepMin"`
	CookMin      int    `json:"cookMin"`
	// Servings is how many it makes.
	Servings int    `json:"servings"`
	Note     string `json:"note"`
	// Description is the recipe's own words about it.
	Description string `json:"description"`
	// EditURL is where the recipe is edited, in Mealie. Only a parent is sent
	// it, and only once the address is set in Admin.
	EditURL string `json:"editUrl,omitempty"`
}

// MealRecipeList is the answer from GET /api/v1/meals/recipes: the recipes
// that are not archived, by title.
type MealRecipeList struct {
	Recipes []MealRecipeSummary `json:"recipes"`
}

// MealIngredient is one ingredient of a recipe, scaled to the servings asked.
type MealIngredient struct {
	ID int64 `json:"id"`
	// Name is the ingredient alone ("onion"); empty when the recipe gave only a
	// line, which is in Text.
	Name string `json:"name"`
	// Text is the line as the recipe wrote it, when it gave one.
	Text string `json:"text"`
	// Quantity is a decimal as text ("1.5"); left out when the ingredient has
	// none ("salt").
	Quantity *string `json:"quantity,omitempty"`
	Unit     string  `json:"unit"`
	Note     string  `json:"note"`
}

// MealStep is one step of a recipe and the ingredients it uses.
type MealStep struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
	// Uses are ids of this recipe's ingredients.
	Uses []int64 `json:"uses"`
}

// MealPrepStep is something to do ahead of the dinner.
type MealPrepStep struct {
	ID         int64  `json:"id"`
	Text       string `json:"text"`
	DaysBefore int    `json:"daysBefore"`
	// AtTime is HH:MM; left out for no set time.
	AtTime *string `json:"atTime,omitempty"`
}

// MealRecipe is one recipe in full, scaled to the servings asked for.
type MealRecipe struct {
	MealRecipeSummary `tstype:",extends"`
	// BaseServings is how many the recipe itself makes. Servings, from the
	// summary, is how many the quantities are for: the servings asked, or the
	// same as BaseServings.
	BaseServings int              `json:"baseServings"`
	SourceURL    string           `json:"sourceUrl,omitempty"`
	Ingredients  []MealIngredient `json:"ingredients"`
	Steps        []MealStep       `json:"steps"`
	Prep         []MealPrepStep   `json:"prep"`
}
