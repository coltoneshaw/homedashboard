-- +goose Up
-- Meals: the get-ahead steps of a planned dinner, copied from the recipe's
-- prep steps when the day is planned. The text is copied and nothing points
-- back at the recipe's step, so editing the recipe or a sync that replaces it
-- leaves the days alone. A step belongs to its day and goes with it. person_id
-- is set only when a parent gives the step to someone; without it the step is
-- the day's cook's, or the family's when the day has none. done_at and
-- done_by_id are both set or both empty; a person who is removed leaves
-- done_by_id empty and the step still done.
CREATE TABLE meal_prep_steps (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    plan_id    BIGINT      NOT NULL REFERENCES meal_plan (id) ON DELETE CASCADE,
    text       TEXT        NOT NULL CHECK (char_length(text) BETWEEN 1 AND 200),
    do_on      DATE        NOT NULL,
    at_time    TIME        NULL,
    person_id  BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    done_at    TIMESTAMPTZ NULL,
    done_by_id BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT meal_prep_steps_done_check CHECK (done_at IS NOT NULL OR done_by_id IS NULL)
);
CREATE INDEX meal_prep_steps_plan_idx ON meal_prep_steps (plan_id, do_on, at_time, id);
CREATE INDEX meal_prep_steps_open_idx ON meal_prep_steps (do_on) WHERE done_at IS NULL;

-- +goose Down
DROP TABLE meal_prep_steps;
