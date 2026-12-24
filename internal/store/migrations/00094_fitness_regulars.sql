-- +goose Up
-- A regular workout is a named session a person does again and again: a run
-- with a planned distance (the name is its type: Easy run, Long run), or a
-- lift of exercises in order, each with its sets, its reps or seconds, a
-- starting weight and the step to add when it went as planned. A plan day and
-- a logged workout may name the regular they come from, and only one of the
-- same person: the schema says so (the kind is the API's to check).
CREATE TABLE fitness_regulars (
    id                      BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    person_id               BIGINT      NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    name                    TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 40),
    kind                    TEXT        NOT NULL CHECK (kind IN ('run', 'lift')),
    planned_hundredth_miles INT         NULL CHECK (planned_hundredth_miles BETWEEN 1 AND 10000),
    created_at              TIMESTAMPTZ NOT NULL,
    CHECK (kind = 'run' OR planned_hundredth_miles IS NULL),
    UNIQUE (id, person_id)
);
CREATE UNIQUE INDEX fitness_regulars_name_key ON fitness_regulars (person_id, lower(name));

CREATE TABLE fitness_regular_lifts (
    regular_id    BIGINT NOT NULL REFERENCES fitness_regulars (id) ON DELETE CASCADE,
    position      INT    NOT NULL CHECK (position BETWEEN 1 AND 20),
    exercise      TEXT   NOT NULL CHECK (length(exercise) BETWEEN 1 AND 40),
    sets          INT    NOT NULL CHECK (sets BETWEEN 1 AND 20),
    reps          INT    NULL CHECK (reps BETWEEN 1 AND 100),
    seconds       INT    NULL CHECK (seconds BETWEEN 1 AND 3600),
    tenth_lb      INT    NOT NULL CHECK (tenth_lb BETWEEN 0 AND 30000),
    step_tenth_lb INT    NOT NULL CHECK (step_tenth_lb BETWEEN 0 AND 1000),
    CHECK ((reps IS NULL) <> (seconds IS NULL)),
    PRIMARY KEY (regular_id, position)
);

ALTER TABLE fitness_plan_days
    ADD COLUMN regular_id BIGINT NULL,
    ADD CONSTRAINT fitness_plan_days_regular_fkey FOREIGN KEY (regular_id, person_id)
        REFERENCES fitness_regulars (id, person_id) ON DELETE SET NULL (regular_id);

ALTER TABLE fitness_workouts
    ADD COLUMN regular_id BIGINT NULL,
    ADD CONSTRAINT fitness_workouts_regular_fkey FOREIGN KEY (regular_id, person_id)
        REFERENCES fitness_regulars (id, person_id) ON DELETE SET NULL (regular_id);

-- +goose Down
-- Down removes the regular workouts and what names them.
ALTER TABLE fitness_workouts DROP CONSTRAINT fitness_workouts_regular_fkey, DROP COLUMN regular_id;
ALTER TABLE fitness_plan_days DROP CONSTRAINT fitness_plan_days_regular_fkey, DROP COLUMN regular_id;
DROP TABLE fitness_regular_lifts;
DROP TABLE fitness_regulars;
