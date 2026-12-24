-- +goose Up
-- Meals: a recipe may say nothing about how many it serves. Until now a recipe
-- Mealie gave no servings for was stored as serves 1, which cannot be told
-- from a real serves 1. NULL is "not known". Old rows are left as they are,
-- because the two cannot be told apart now: the next sync writes NULL for each
-- recipe where Mealie gives none.
ALTER TABLE meal_recipes DROP CONSTRAINT meal_recipes_servings_check;
ALTER TABLE meal_recipes ALTER COLUMN servings DROP NOT NULL;
ALTER TABLE meal_recipes ADD CONSTRAINT meal_recipes_servings_check
    CHECK (servings IS NULL OR (servings > 0 AND servings <= 200));

-- +goose Down
UPDATE meal_recipes SET servings = 1 WHERE servings IS NULL;
ALTER TABLE meal_recipes DROP CONSTRAINT meal_recipes_servings_check;
ALTER TABLE meal_recipes ALTER COLUMN servings SET NOT NULL;
ALTER TABLE meal_recipes ADD CONSTRAINT meal_recipes_servings_check
    CHECK (servings > 0 AND servings <= 200);
