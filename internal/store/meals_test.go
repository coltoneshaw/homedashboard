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
	registerRoundTrip("63_meal_plan", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO meal_plan (on_date, recipe_id, title, cook_person_id, serve_time, servings, note, set_by_id, created_at, updated_at)
			SELECT '2026-12-20', r.id, r.title, p.id, '18:30', 4, 'Early', p.id, $1, $1
			FROM meal_recipes r, people p WHERE r.title = 'Round trip stew' AND p.name = 'Round Trip Kid'`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO meal_plan (on_date, title, created_at, updated_at) VALUES ('2026-12-21', 'Pizza night', $1, $1)`, foundationAt)
	})
}

func init() {
	registerRoundTrip("65_meal_groceries", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO list_items (list_id, name, quantity_milli, unit, label, note, ref, day, merges, added_by_id, ticked_at, ticked_by_id, created_at)
			SELECT (SELECT id FROM lists WHERE kind = 'meals.groceries'), 'Carrots', 1500, 'lb', 'Costco', 'bagged', r.id::text, '2026-12-20', true, p.id, $1, p.id, $1
			FROM meal_recipes r, people p WHERE r.title = 'Round trip stew' AND p.name = 'Round Trip Kid'`, foundationAt)
		foundationExec(ctx, t, db, `INSERT INTO list_items (list_id, name, merges, created_at) VALUES ((SELECT id FROM lists WHERE kind = 'meals.groceries'), 'Salt', true, $1)`, foundationAt)
	})
}

func init() {
	registerRoundTrip("73_meal_recipe_images", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `UPDATE meal_recipes SET image_token = 'abcd' WHERE title = 'Round trip stew'`)
		foundationExec(ctx, t, db, `
			INSERT INTO meal_recipe_images (recipe_id, size, token, content_type, bytes, fetched_at)
			SELECT id, 'card', 'abcd', 'image/jpeg', '\xffd8ff00'::bytea, $1 FROM meal_recipes WHERE title = 'Round trip stew'`, foundationAt)
	})
}

func init() {
	registerRoundTrip("77_meal_stock", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO meal_stock (name, place, count, is_meal, created_at, updated_at)
			VALUES ('Round trip lasagna', 'Freezer', 2, TRUE, $1, $1)`, foundationAt)
	})
}

func init() {
	registerRoundTrip("79_meal_recipe_servings_unknown", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO meal_recipes (title, servings, created_at, updated_at) VALUES ('Round trip no servings', NULL, $1, $1)`, foundationAt)
	})
}

func init() {
	registerRoundTrip("80_meal_prep_steps", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO meal_prep_steps (plan_id, text, do_on, at_time, person_id, done_at, done_by_id, created_at)
			SELECT m.id, 'Thaw the stock', '2026-12-19', '09:00', p.id, $1, p.id, $1
			FROM meal_plan m, people p WHERE m.on_date = '2026-12-20' AND p.name = 'Round Trip Kid'`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO meal_prep_steps (plan_id, text, do_on, created_at)
			SELECT id, 'Set the table', '2026-12-20', $1 FROM meal_plan WHERE on_date = '2026-12-20'`, foundationAt)
	})
}
