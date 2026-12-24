-- +goose Up
-- Meals: recipes with their ingredients, steps and prep steps. The recipes
-- come from Mealie: source_id is Mealie's id for one, and a sync rewrites the
-- title, ingredients and steps. The cook and the prep steps are ours and a
-- sync leaves them. A recipe taken off is archived, not deleted, so a plan day
-- that used it keeps its title. A removed person leaves a recipe with no cook.
CREATE TABLE meal_recipes (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title          TEXT        NOT NULL CHECK (char_length(title) BETWEEN 1 AND 120),
    description    TEXT        NOT NULL DEFAULT '' CHECK (char_length(description) <= 2000),
    source_id      TEXT        NULL CHECK (char_length(source_id) BETWEEN 1 AND 100),
    source_updated_at TIMESTAMPTZ NULL,
    servings       INT         NOT NULL CHECK (servings > 0 AND servings <= 200),
    prep_min       INT         NOT NULL DEFAULT 0 CHECK (prep_min >= 0 AND prep_min <= 1440),
    cook_min       INT         NOT NULL DEFAULT 0 CHECK (cook_min >= 0 AND cook_min <= 1440),
    note           TEXT        NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    source_url     TEXT        NOT NULL DEFAULT '' CHECK (char_length(source_url) <= 500 AND (source_url = '' OR source_url ~ '^https?://')),
    cook_person_id BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    archived_at    TIMESTAMPTZ NULL,
    created_at     TIMESTAMPTZ NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX meal_recipes_source_key ON meal_recipes (source_id) WHERE source_id IS NOT NULL;
CREATE INDEX meal_recipes_live_idx ON meal_recipes (title, id) WHERE archived_at IS NULL;

-- An ingredient with no quantity is allowed ("salt"). The quantity is in
-- thousandths (internal/quantity).
CREATE TABLE meal_recipe_ingredients (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    recipe_id      BIGINT NOT NULL REFERENCES meal_recipes (id) ON DELETE CASCADE,
    sort_order     INT    NOT NULL DEFAULT 0,
    name           TEXT   NOT NULL DEFAULT '' CHECK (char_length(name) <= 80),
    original_text  TEXT   NOT NULL DEFAULT '' CHECK (char_length(original_text) <= 300),
    quantity_milli BIGINT NULL CHECK (quantity_milli > 0 AND quantity_milli <= 1000000000),
    unit           TEXT   NOT NULL DEFAULT '' CHECK (char_length(unit) <= 20),
    note           TEXT   NOT NULL DEFAULT '' CHECK (char_length(note) <= 120),
    CONSTRAINT meal_recipe_ingredients_recipe_key UNIQUE (id, recipe_id),
    CONSTRAINT meal_recipe_ingredients_words_check CHECK (name <> '' OR original_text <> '')
);
CREATE INDEX meal_recipe_ingredients_recipe_idx ON meal_recipe_ingredients (recipe_id, sort_order, id);

CREATE TABLE meal_recipe_steps (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    recipe_id  BIGINT NOT NULL REFERENCES meal_recipes (id) ON DELETE CASCADE,
    sort_order INT    NOT NULL DEFAULT 0,
    text       TEXT   NOT NULL CHECK (char_length(text) BETWEEN 1 AND 500),
    CONSTRAINT meal_recipe_steps_recipe_key UNIQUE (id, recipe_id)
);
CREATE INDEX meal_recipe_steps_recipe_idx ON meal_recipe_steps (recipe_id, sort_order, id);

-- The ingredients a step uses. The recipe is on the row twice over so the
-- schema itself refuses a step that uses another recipe's ingredient.
CREATE TABLE meal_recipe_step_ingredients (
    step_id       BIGINT NOT NULL,
    ingredient_id BIGINT NOT NULL,
    recipe_id     BIGINT NOT NULL REFERENCES meal_recipes (id) ON DELETE CASCADE,
    PRIMARY KEY (step_id, ingredient_id),
    FOREIGN KEY (step_id, recipe_id) REFERENCES meal_recipe_steps (id, recipe_id) ON DELETE CASCADE,
    FOREIGN KEY (ingredient_id, recipe_id) REFERENCES meal_recipe_ingredients (id, recipe_id) ON DELETE CASCADE
);

-- Something to do ahead of the dinner: "Thaw the chicken", a day or more
-- before, or at a time on the day itself.
CREATE TABLE meal_prep_templates (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    recipe_id   BIGINT NOT NULL REFERENCES meal_recipes (id) ON DELETE CASCADE,
    sort_order  INT    NOT NULL DEFAULT 0,
    text        TEXT   NOT NULL CHECK (char_length(text) BETWEEN 1 AND 200),
    days_before INT    NOT NULL DEFAULT 0 CHECK (days_before >= 0 AND days_before <= 30),
    at_time     TIME   NULL
);
CREATE INDEX meal_prep_templates_recipe_idx ON meal_prep_templates (recipe_id, sort_order, id);

-- +goose Down
DROP TABLE meal_prep_templates;
DROP TABLE meal_recipe_step_ingredients;
DROP TABLE meal_recipe_steps;
DROP TABLE meal_recipe_ingredients;
DROP TABLE meal_recipes;
