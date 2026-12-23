-- +goose Up
-- The source's short name for a recipe (Mealie's slug), kept so a screen can
-- link a parent to the recipe where it is edited.
ALTER TABLE meal_recipes
    ADD COLUMN source_slug TEXT NOT NULL DEFAULT '' CHECK (char_length(source_slug) <= 200);

-- +goose Down
ALTER TABLE meal_recipes DROP COLUMN source_slug;
