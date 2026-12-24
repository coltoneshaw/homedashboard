package wire

// MealRecipeSummary is a recipe as the list and the picker read it.
type MealRecipeSummary struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	// CookPersonID is who usually cooks it.
	CookPersonID *int64 `json:"cookPersonId,omitempty"`
	PrepMin      int    `json:"prepMin"`
	CookMin      int    `json:"cookMin"`
	// Servings is how many it makes. Left out when the recipe does not say.
	Servings *int   `json:"servings,omitempty"`
	Note     string `json:"note"`
	// Description is the recipe's own words about it.
	Description string `json:"description"`
	// EditURL is where the recipe is edited, in Mealie. Only a parent is sent
	// it, and only once the address is set in Admin.
	EditURL string `json:"editUrl,omitempty"`
	// PhotoURL is where the recipe's picture is: a path under /api/v1 that an
	// enrolled screen may ask for, with ?size=card and ?v= (the picture's
	// version, so a new picture is a new address and this one may be cached for
	// good). Change size=card to size=full for the larger one. Left out when
	// the recipe has no picture.
	PhotoURL string `json:"photoUrl,omitempty"`
	// PrepCount is how many get-ahead steps the recipe has.
	PrepCount int `json:"prepCount"`
}

// MealRecipeList is the answer from GET /api/v1/meals/recipes: the recipes
// that are not archived, by title.
type MealRecipeList struct {
	Recipes []MealRecipeSummary `json:"recipes"`
}

// MealIngredient is one ingredient of a recipe, scaled to the servings asked.
type MealIngredient struct {
	ID int64 `json:"id"`
	// Name is the ingredient alone ("onion"). A line Mealie never parsed (no
	// food, only words) is read by the server into quantity, unit, name and
	// note when it is sure ("2 cups flour, sifted"). When it is not, Name is
	// the whole line, as long as the line is at most 80 characters, and empty
	// past that, and Quantity and Unit are left out and empty. Text is the
	// line as written in either case.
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
	// same as BaseServings. Both are left out when the recipe does not say
	// how many it serves; then the quantities are as the recipe wrote them
	// and servings asked for is ignored.
	BaseServings *int `json:"baseServings,omitempty"`
	// PhotoFullURL is the larger picture: PhotoURL's route with size=full and
	// the same v. A screen uses both addresses as sent. Left out with no
	// picture. When the recipe's original is not usable it answers the card.
	PhotoFullURL string           `json:"photoFullUrl,omitempty"`
	SourceURL    string           `json:"sourceUrl,omitempty"`
	Ingredients  []MealIngredient `json:"ingredients"`
	Steps        []MealStep       `json:"steps"`
	Prep         []MealPrepStep   `json:"prep"`
}

// MealToBuy is what a planned day still needs from the store. Count is 0 for
// nothing; FirstName is the first item's name, left out when there is none.
type MealToBuy struct {
	Count     int    `json:"count" minimum:"0"`
	FirstName string `json:"firstName,omitempty"`
}

// MealPlanPrep is one thing to do ahead of a planned dinner. ID is the to-do's
// id. DoOn is the day to do it.
type MealPlanPrep struct {
	ID       int64  `json:"id"`
	Text     string `json:"text"`
	DoOn     string `json:"doOn" format:"date"`
	AtTime   string `json:"atTime,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	PersonID *int64 `json:"personId,omitempty"`
	DoneAt   string `json:"doneAt,omitempty" format:"date-time"`
	// CanTick is whether this reader may tick the step: the who rule alone, the
	// one PUT /todos/mealPrep/{id}/done applies. A locked screen is not part of
	// it (the platform answers 423 to a change there), and a bare wall is true,
	// because the tick then asks which of you.
	CanTick bool `json:"canTick"`
	// CanUntick is whether this reader may take the tick back: false when the
	// step is not ticked; else the one who ticked it or a parent for a family
	// step, the person or a parent for a person's own. Always sent.
	CanUntick bool `json:"canUntick"`
}

// GiveMealPrep is the body of PUT /api/v1/meals/prep/{id}/person. PersonID is
// left out to take the step back to the day's cook.
type GiveMealPrep struct {
	PersonID *int64 `json:"personId,omitempty" minimum:"1"`
}

// MealPlanDay is one day's dinner. Planned is false for a day with none, and
// then only Date, ToBuy and Prep are set. Title is the day's own: for a day
// with a recipe it is the recipe's title as it was when the day was planned
// (and as a later rename updated it), so it reads right when the recipe is
// archived, and RecipeID is then left out. CookPersonID is the day's cook, else
// the recipe's usual cook. ServeTime is HH:MM: the day's, else the household's
// dinner time. Servings is the day's, else the recipe's.
type MealPlanDay struct {
	Date         string `json:"date" format:"date"`
	Planned      bool   `json:"planned"`
	Title        string `json:"title,omitempty"`
	RecipeID     *int64 `json:"recipeId,omitempty"`
	CookPersonID *int64 `json:"cookPersonId,omitempty"`
	ServeTime    string `json:"serveTime,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	Servings     *int   `json:"servings,omitempty"`
	// TotalMin is the recipe's prep and cook minutes together; left out for a
	// day with no recipe, one whose recipe is gone, or a sum of 0.
	TotalMin *int   `json:"totalMin,omitempty" minimum:"1"`
	Note     string `json:"note,omitempty"`
	// PhotoURL is the day's recipe's, as on MealRecipeSummary; left out for a
	// day with no recipe or a recipe with no picture.
	PhotoURL string         `json:"photoUrl,omitempty"`
	ToBuy    MealToBuy      `json:"toBuy"`
	Prep     []MealPlanPrep `json:"prep"`
}

// MealPlan is the answer from GET /api/v1/meals/plan: one entry for every date
// in the range, in order.
type MealPlan struct {
	Days []MealPlanDay `json:"days"`
}

// CopyMealPlanWeek is the body of POST /api/v1/meals/plan/copy. Both days are
// Mondays.
type CopyMealPlanWeek struct {
	FromMonday string `json:"fromMonday" format:"date" doc:"The Monday of the week to copy from."`
	ToMonday   string `json:"toMonday" format:"date" doc:"The Monday of the week to fill."`
}

// MealPlanCopy is the answer from POST /api/v1/meals/plan/copy: the seven days
// of the target week as GET /meals/plan sends them, and which of them were
// filled.
type MealPlanCopy struct {
	Days []MealPlanDay `json:"days"`
	// CopiedDays are the dates filled by this copy, in order; [] when none.
	CopiedDays []string `json:"copiedDays" format:"date"`
}

// SetMealPlanServings is the body of PUT /api/v1/meals/plan/{date}/servings.
type SetMealPlanServings struct {
	Servings int `json:"servings" minimum:"1" maximum:"200" doc:"How many the day serves."`
}

// SetMealPlanDay is the body of PUT /api/v1/meals/plan/{date}. Exactly one of
// RecipeID and Title is given.
type SetMealPlanDay struct {
	RecipeID     *int64  `json:"recipeId,omitempty" minimum:"1"`
	Title        *string `json:"title,omitempty" minLength:"1" maxLength:"120"`
	CookPersonID *int64  `json:"cookPersonId,omitempty" minimum:"1"`
	ServeTime    *string `json:"serveTime,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	Servings     *int    `json:"servings,omitempty" minimum:"1" maximum:"200"`
	Note         *string `json:"note,omitempty" maxLength:"500"`
}

// MealGroceryItem is one thing on the grocery list. Quantity is a decimal as
// text ("1.5"), left out when there is none. IsGot is true once it is ticked,
// and TickedBy is who ticked it, when a person did. AddedBy is who put it on
// the list; neither is set at a bare wall.
type MealGroceryItem struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Quantity *string `json:"quantity,omitempty"`
	Unit     string  `json:"unit"`
	Store    string  `json:"store"`
	Note     string  `json:"note"`
	ForDate  *string `json:"forDate,omitempty" format:"date"`
	RecipeID *int64  `json:"recipeId,omitempty"`
	IsGot    bool    `json:"isGot"`
	TickedBy *int64  `json:"tickedBy,omitempty"`
	AddedBy  *int64  `json:"addedBy,omitempty"`
	// CanRemove is whether the reader may take the item off: a parent, or the
	// signed-in person who added it while it is open.
	CanRemove bool `json:"canRemove"`
}

// MealGroceryList is the answer from GET /api/v1/meals/groceries: the open
// items in the order they were added, then the ticked ones, newest first.
type MealGroceryList struct {
	Items []MealGroceryItem `json:"items"`
}

// AddMealGrocery is the body of POST /api/v1/meals/groceries.
type AddMealGrocery struct {
	Name     string  `json:"name" minLength:"1" maxLength:"80"`
	Quantity *string `json:"quantity,omitempty" maxLength:"20" doc:"A decimal with at most three places, above 0."`
	Unit     string  `json:"unit,omitempty" maxLength:"20"`
	Store    string  `json:"store,omitempty" maxLength:"40"`
	Note     string  `json:"note,omitempty" maxLength:"200"`
	ForDate  *string `json:"forDate,omitempty" format:"date"`
}

// AddMealRecipeToList is the body of POST /api/v1/meals/groceries/from-recipe.
// IngredientIds left out means every ingredient; the ids are the ones the
// recipe was last read with, and a recipe the source has replaced since no
// longer has them.
type AddMealRecipeToList struct {
	RecipeID      int64   `json:"recipeId" minimum:"1"`
	Date          *string `json:"date,omitempty" format:"date" doc:"The day the dinner is for. Set on each item this adds."`
	Servings      *int    `json:"servings,omitempty" minimum:"1" maximum:"200" doc:"Scale the amounts to this many servings. Left out, the recipe's own."`
	IngredientIDs []int64 `json:"ingredientIds,omitempty" minItems:"1" maxItems:"60" doc:"Which ingredients to add. Left out, all of them."`
}

// MealRecipeAdded is the answer from POST /api/v1/meals/groceries/from-recipe.
// Items are the list items the add made or grew, as they are now, in the order
// of the recipe's ingredients. Unscaled names the lines added as written because
// they have no amount to scale; it is empty unless servings differ from the
// recipe's own.
type MealRecipeAdded struct {
	Items    []MealGroceryItem `json:"items"`
	Unscaled []string          `json:"unscaled"`
}

// MealStockItem is one thing in the house. Count is above 0 on a read; the
// answer to a count that reached zero is the row as it was, with count 0, and
// the row is gone after.
type MealStockItem struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Place  string `json:"place" enum:"Freezer,Fridge,Pantry" tstype:"'Freezer' | 'Fridge' | 'Pantry'"`
	Count  int    `json:"count" minimum:"0" maximum:"999"`
	IsMeal bool   `json:"isMeal"`
}

// MealStockList is the answer from GET /api/v1/meals/stock, by name.
type MealStockList struct {
	Items []MealStockItem `json:"items"`
}

// AddMealStock is the body of POST /api/v1/meals/stock. Place is Freezer when
// left out, Count is 1, IsMeal false.
type AddMealStock struct {
	Name   string `json:"name" minLength:"1" maxLength:"80"`
	Place  string `json:"place,omitempty" enum:"Freezer,Fridge,Pantry" tstype:"'Freezer' | 'Fridge' | 'Pantry'"`
	Count  int    `json:"count,omitempty" minimum:"1" maximum:"999"`
	IsMeal bool   `json:"isMeal,omitempty"`
}

// CountMealStock is the body of PUT /api/v1/meals/stock/{id}/count: how many
// to add (above 0) or take (below 0). It is never 0.
type CountMealStock struct {
	By int `json:"by" minimum:"-999" maximum:"999"`
}

// MealPrepStepIn is one get-ahead step in the body of PUT
// /api/v1/meals/recipes/{id}/ours. AtTime is HH:MM; left out for no set time.
type MealPrepStepIn struct {
	Text       string  `json:"text" minLength:"1" maxLength:"200"`
	DaysBefore int     `json:"daysBefore" minimum:"0" maximum:"14"`
	AtTime     *string `json:"atTime,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
}

// SetMealRecipeOurs is the body of PUT /api/v1/meals/recipes/{id}/ours: all of
// what the household keeps on a recipe, replaced whole. No CookPersonID clears
// the cook; an empty Prep clears the steps.
type SetMealRecipeOurs struct {
	CookPersonID *int64           `json:"cookPersonId,omitempty" minimum:"1"`
	Prep         []MealPrepStepIn `json:"prep" maxItems:"10"`
}
