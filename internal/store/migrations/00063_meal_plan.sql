-- +goose Up
-- Meals: one dinner a day. A day has a recipe, or only a title, or both. The
-- title is copied from the recipe when the day is planned, so the day still
-- reads right when the recipe is later archived or renamed. A recipe that is
-- deleted leaves the day with its title; a removed person leaves it with no
-- cook. The cook, time and servings are the day's own when set and fall back
-- to the recipe's and the household's.
CREATE TABLE meal_plan (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    on_date        DATE        NOT NULL UNIQUE,
    recipe_id      BIGINT      NULL REFERENCES meal_recipes (id) ON DELETE SET NULL,
    title          TEXT        NULL CHECK (char_length(title) BETWEEN 1 AND 120),
    cook_person_id BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    serve_time     TIME        NULL,
    servings       INT         NULL CHECK (servings > 0 AND servings <= 200),
    note           TEXT        NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    set_by_id      BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    created_at     TIMESTAMPTZ NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL,
    CONSTRAINT meal_plan_something_check CHECK (recipe_id IS NOT NULL OR title IS NOT NULL)
);
CREATE INDEX meal_plan_recipe_idx ON meal_plan (recipe_id) WHERE recipe_id IS NOT NULL;

-- +goose Down
DROP TABLE meal_plan;
