package meals

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// recipe is one row of meal_recipes.
type recipe struct {
	ID          int64
	Title       string
	Description string
	SourceID    *string
	SourceAt    *time.Time
	// Servings is how many it makes; nil when the source does not say.
	Servings     *int
	PrepMin      int
	CookMin      int
	Note         string
	SourceURL    string
	SourceSlug   string
	CookPersonID *int64
	// PrepCount is how many get-ahead steps it has.
	PrepCount int
	// ImageToken is Mealie's name for the recipe's picture, "" for none.
	ImageToken string
}

// activeCook reads a recipe's usual cook only while that person is active, so
// an inactive cook is not named on any read.
const activeCook = `(SELECT pe.id FROM people pe WHERE pe.id = meal_recipes.cook_person_id AND pe.active) AS cook_person_id`

// prepCount counts a recipe's get-ahead steps in the same query that reads it.
const prepCount = `(SELECT count(*) FROM meal_prep_templates t WHERE t.recipe_id = meal_recipes.id) AS prep_count`

// activePerson is the SQL that reads a person column only while that person is
// active, NULL otherwise: the one rule for naming a cook, a step's person or
// anyone else a read would put on a screen or a list. activeCook is it for the
// recipe's own column.
func activePerson(column string) string {
	return `(SELECT pe.id FROM people pe WHERE pe.id = ` + column + ` AND pe.active)`
}

// syncColumns is recipeColumns with the stored cook, for the sync's locked read (a
// subselect cannot sit in a FOR UPDATE row read).
const syncColumns = `id, title, description, source_id, source_updated_at, servings, prep_min, cook_min, note, source_url, source_slug, cook_person_id, 0, image_token`

const recipeColumns = `id, title, description, source_id, source_updated_at, servings, prep_min, cook_min, note, source_url, source_slug, ` + activeCook + `, ` + prepCount + `, image_token`

func scanRecipe(row store.Row) (recipe, error) {
	var r recipe
	err := row.Scan(&r.ID, &r.Title, &r.Description, &r.SourceID, &r.SourceAt, &r.Servings, &r.PrepMin, &r.CookMin, &r.Note, &r.SourceURL, &r.SourceSlug, &r.CookPersonID, &r.PrepCount, &r.ImageToken)
	return r, err
}

// ingredient is one row of meal_recipe_ingredients. Milli is the quantity in
// thousandths, nil for none.
type ingredient struct {
	ID    int64
	Name  string
	Text  string
	Milli *int64
	Unit  string
	Note  string
}

func scanIngredient(row store.Row) (ingredient, error) {
	var i ingredient
	err := row.Scan(&i.ID, &i.Name, &i.Text, &i.Milli, &i.Unit, &i.Note)
	return i, err
}

// step is one row of meal_recipe_steps and the ingredient ids it uses.
type step struct {
	ID   int64
	Text string
	Uses []int64
}

// prepStep is one row of meal_prep_templates. AtTime is HH:MM or nil.
type prepStep struct {
	ID         int64
	Text       string
	DaysBefore int
	AtTime     *string
}

func scanPrep(row store.Row) (prepStep, error) {
	var p prepStep
	err := row.Scan(&p.ID, &p.Text, &p.DaysBefore, &p.AtTime)
	return p, err
}

// listRecipes returns the recipes that are not archived, by title.
func listRecipes(ctx context.Context, q store.Querier) ([]recipe, error) {
	return store.QueryAll(ctx, q, "list recipes", scanRecipe,
		`SELECT `+recipeColumns+` FROM meal_recipes WHERE archived_at IS NULL ORDER BY lower(title), id`)
}

// countRecipes is how many recipes are not archived.
func countRecipes(ctx context.Context, q store.Querier) (int, error) {
	return store.QueryOne(ctx, q, "count recipes", store.Value[int],
		`SELECT count(*) FROM meal_recipes WHERE archived_at IS NULL`)
}

// getRecipe returns one recipe that is not archived. ErrNotFound otherwise.
func getRecipe(ctx context.Context, q store.Querier, id int64) (recipe, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get recipe %d", id), scanRecipe,
		`SELECT `+recipeColumns+` FROM meal_recipes WHERE id = $1 AND archived_at IS NULL`, id)
}

// insertRecipe adds a recipe row. ErrReferenced when the cook is not a person;
// ErrConflict when the source id is taken.
func insertRecipe(ctx context.Context, q store.Querier, r *recipe, at time.Time) (int64, error) {
	return store.QueryOne(ctx, q, "insert recipe", store.Value[int64], `
		INSERT INTO meal_recipes (title, description, source_id, source_updated_at, servings, prep_min, cook_min,
		                          note, source_url, source_slug, cook_person_id, image_token, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $13)
		RETURNING id`,
		r.Title, r.Description, r.SourceID, r.SourceAt, r.Servings, r.PrepMin, r.CookMin, r.Note, r.SourceURL, r.SourceSlug, r.CookPersonID, r.ImageToken, at)
}

// updateSourced rewrites what the source owns of a recipe: not the cook. It
// brings an archived recipe back. ErrNotFound when there is no such row.
func updateSourced(ctx context.Context, q store.Querier, r *recipe, at time.Time) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("update recipe %d", r.ID), `
		UPDATE meal_recipes
		SET title = $2, description = $3, source_updated_at = $4, servings = $5, prep_min = $6, cook_min = $7,
		    note = $8, source_url = $9, source_slug = $10, image_token = $11, archived_at = NULL, updated_at = $12
		WHERE id = $1`,
		r.ID, r.Title, r.Description, r.SourceAt, r.Servings, r.PrepMin, r.CookMin, r.Note, r.SourceURL, r.SourceSlug, r.ImageToken, at)
}

// recipeBySource finds a recipe by the source's id, archived or not.
// ErrNotFound when there is none.
func recipeBySource(ctx context.Context, q store.Querier, sourceID string) (recipe, error) {
	return store.QueryOne(ctx, q, "recipe by source", scanRecipe,
		`SELECT `+syncColumns+` FROM meal_recipes WHERE source_id = $1 FOR UPDATE`, sourceID)
}

// recipeArchived is whether a recipe is archived.
func recipeArchived(ctx context.Context, q store.Querier, id int64) (bool, error) {
	return store.QueryOne(ctx, q, "recipe archived", store.Value[bool],
		`SELECT archived_at IS NOT NULL FROM meal_recipes WHERE id = $1`, id)
}

// archiveBySource retires a recipe by the source's id. ErrNotFound when it is
// archived or gone.
func archiveBySource(ctx context.Context, q store.Querier, sourceID string, at time.Time) error {
	return store.ExecOne(ctx, q, "archive recipe by source",
		`UPDATE meal_recipes SET archived_at = $2, updated_at = $2 WHERE source_id = $1 AND archived_at IS NULL`, sourceID, at)
}

// dropImagesBySource removes the kept pictures of the recipe with the source's
// id.
func dropImagesBySource(ctx context.Context, q store.Querier, sourceID string) error {
	return store.Exec(ctx, q, "drop images of archived recipe",
		`DELETE FROM meal_recipe_images WHERE recipe_id IN (SELECT id FROM meal_recipes WHERE source_id = $1)`, sourceID)
}

// clearRecipeChildren removes a recipe's ingredients and steps, which the
// source owns. What a step uses goes with them. The prep steps are ours and
// stay.
func clearRecipeChildren(ctx context.Context, q store.Querier, id int64) error {
	for _, table := range []string{"meal_recipe_steps", "meal_recipe_ingredients"} {
		if err := store.Exec(ctx, q, "clear "+table, `DELETE FROM `+table+` WHERE recipe_id = $1`, id); err != nil {
			return err
		}
	}
	return nil
}

// insertIngredient adds an ingredient and returns its id.
func insertIngredient(ctx context.Context, q store.Querier, recipeID int64, order int, i ingredient) (int64, error) {
	return store.QueryOne(ctx, q, "insert ingredient", store.Value[int64], `
		INSERT INTO meal_recipe_ingredients (recipe_id, sort_order, name, original_text, quantity_milli, unit, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`,
		recipeID, order, i.Name, i.Text, i.Milli, i.Unit, i.Note)
}

// insertStep adds a step and the ingredients it uses.
func insertStep(ctx context.Context, q store.Querier, recipeID int64, order int, text string, uses []int64) error {
	id, err := store.QueryOne(ctx, q, "insert step", store.Value[int64], `
		INSERT INTO meal_recipe_steps (recipe_id, sort_order, text) VALUES ($1, $2, $3) RETURNING id`,
		recipeID, order, text)
	if err != nil {
		return err
	}
	for _, ing := range uses {
		if err := store.Exec(ctx, q, "insert step ingredient", `
			INSERT INTO meal_recipe_step_ingredients (step_id, ingredient_id, recipe_id) VALUES ($1, $2, $3)`,
			id, ing, recipeID); err != nil {
			return err
		}
	}
	return nil
}

// insertPrep adds a prep step.
func insertPrep(ctx context.Context, q store.Querier, recipeID int64, order int, p prepStep) error {
	return store.Exec(ctx, q, "insert prep step", `
		INSERT INTO meal_prep_templates (recipe_id, sort_order, text, days_before, at_time)
		VALUES ($1, $2, $3, $4, $5::time)`,
		recipeID, order, p.Text, p.DaysBefore, p.AtTime)
}

// recipeIngredients lists a recipe's ingredients in order.
func recipeIngredients(ctx context.Context, q store.Querier, recipeID int64) ([]ingredient, error) {
	return store.QueryAll(ctx, q, "list ingredients", scanIngredient, `
		SELECT id, name, original_text, quantity_milli, unit, note FROM meal_recipe_ingredients
		WHERE recipe_id = $1 ORDER BY sort_order, id`, recipeID)
}

// recipeSteps lists a recipe's steps in order, each with the ids it uses.
func recipeSteps(ctx context.Context, q store.Querier, recipeID int64) ([]step, error) {
	steps, err := store.QueryAll(ctx, q, "list steps", func(r store.Row) (step, error) {
		var s step
		err := r.Scan(&s.ID, &s.Text)
		return s, err
	}, `SELECT id, text FROM meal_recipe_steps WHERE recipe_id = $1 ORDER BY sort_order, id`, recipeID)
	if err != nil {
		return nil, err
	}
	type use struct{ step, ingredient int64 }
	uses, err := store.QueryAll(ctx, q, "list step ingredients", func(r store.Row) (use, error) {
		var u use
		err := r.Scan(&u.step, &u.ingredient)
		return u, err
	}, `
		SELECT u.step_id, u.ingredient_id
		FROM meal_recipe_step_ingredients u
		JOIN meal_recipe_ingredients i ON i.id = u.ingredient_id
		WHERE u.recipe_id = $1 ORDER BY i.sort_order, i.id`, recipeID)
	if err != nil {
		return nil, err
	}
	at := make(map[int64]int, len(steps))
	for i := range steps {
		steps[i].Uses = []int64{}
		at[steps[i].ID] = i
	}
	for _, u := range uses {
		steps[at[u.step]].Uses = append(steps[at[u.step]].Uses, u.ingredient)
	}
	return steps, nil
}

// recipePrep lists a recipe's prep steps in order.
func recipePrep(ctx context.Context, q store.Querier, recipeID int64) ([]prepStep, error) {
	return store.QueryAll(ctx, q, "list prep steps", scanPrep, `
		SELECT id, text, days_before, to_char(at_time, 'HH24:MI') FROM meal_prep_templates
		WHERE recipe_id = $1 ORDER BY sort_order, id`, recipeID)
}

// known is what is kept of a recipe the source has: when the source last
// changed it, and whether it is archived.
type known struct {
	SourceID string
	Title    string
	At       *time.Time
	Image    string
	Archived bool
}

// knownSources lists every recipe that came from the source, archived or not.
func knownSources(ctx context.Context, q store.Querier) ([]known, error) {
	return store.QueryAll(ctx, q, "list sourced recipes", func(r store.Row) (known, error) {
		var k known
		err := r.Scan(&k.SourceID, &k.Title, &k.At, &k.Image, &k.Archived)
		return k, err
	}, `SELECT source_id, title, source_updated_at, image_token, archived_at IS NOT NULL FROM meal_recipes WHERE source_id IS NOT NULL`)
}

// setCook says who usually cooks a recipe.
func setCook(ctx context.Context, q store.Querier, id, personID int64) error {
	return store.ExecOne(ctx, q, "set cook", `UPDATE meal_recipes SET cook_person_id = $2 WHERE id = $1`, id, personID)
}

// unreadLines lists, by the source's recipe id, the lines of kept recipes that
// have no amount, no unit and nothing but the line itself: what Mealie never
// parsed and parseLine did not read when the recipe was last written.
func unreadLines(ctx context.Context, q store.Querier) (map[string][]string, error) {
	type row struct{ source, text string }
	rows, err := store.QueryAll(ctx, q, "list unread ingredient lines", func(r store.Row) (row, error) {
		var o row
		err := r.Scan(&o.source, &o.text)
		return o, err
	}, `SELECT r.source_id, i.original_text
		FROM meal_recipe_ingredients i JOIN meal_recipes r ON r.id = i.recipe_id
		WHERE r.source_id IS NOT NULL AND r.archived_at IS NULL
		  AND i.quantity_milli IS NULL AND i.unit = '' AND i.note = ''
		  AND i.original_text <> '' AND (i.name = '' OR i.name = i.original_text)`)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, o := range rows {
		out[o.source] = append(out[o.source], o.text)
	}
	return out, nil
}

// recipesThere is which of the ids are recipes, archived or not.
func recipesThere(ctx context.Context, q store.Querier, ids []int64) (map[int64]bool, error) {
	out := make(map[int64]bool, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	have, err := store.QueryAll(ctx, q, "recipes there", store.Value[int64], `SELECT id FROM meal_recipes WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range have {
		out[id] = true
	}
	return out, nil
}
