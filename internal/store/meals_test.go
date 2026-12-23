package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	registerRoundTrip("60_meals", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO meal_recipes (title, servings, prep_min, cook_min, cook_person_id, created_at, updated_at)
			SELECT 'Round trip stew', 4, 10, 30, p.id, $1, $1 FROM people p WHERE p.name = 'Round Trip Kid'`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO meal_recipe_ingredients (recipe_id, name, original_text, quantity_milli, unit)
			SELECT id, 'Carrots', '1.5 lb carrots', 1500, 'lb' FROM meal_recipes WHERE title = 'Round trip stew'`)
		foundationExec(ctx, t, db, `
			INSERT INTO meal_recipe_steps (recipe_id, text)
			SELECT id, 'Chop the carrots.' FROM meal_recipes WHERE title = 'Round trip stew'`)
		foundationExec(ctx, t, db, `
			INSERT INTO meal_recipe_step_ingredients (step_id, ingredient_id, recipe_id)
			SELECT s.id, i.id, s.recipe_id FROM meal_recipe_steps s JOIN meal_recipe_ingredients i ON i.recipe_id = s.recipe_id`)
		foundationExec(ctx, t, db, `
			INSERT INTO meal_prep_templates (recipe_id, text, days_before, at_time)
			SELECT id, 'Thaw the stock', 1, '09:00' FROM meal_recipes WHERE title = 'Round trip stew'`)
	})
}

func init() {
	registerRoundTrip("62_meal_plan", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO meal_plan (on_date, recipe_id, title, cook_person_id, serve_time, servings, note, set_by_id, created_at, updated_at)
			SELECT '2026-12-20', r.id, r.title, p.id, '18:30', 4, 'Early', p.id, $1, $1
			FROM meal_recipes r, people p WHERE r.title = 'Round trip stew' AND p.name = 'Round Trip Kid'`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO meal_plan (on_date, title, created_at, updated_at) VALUES ('2026-12-21', 'Pizza night', $1, $1)`, foundationAt)
	})
}
