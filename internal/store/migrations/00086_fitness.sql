-- +goose Up
-- Fitness: what each person plans for a week, and the runs and lifts they did.
-- A plan is a week that repeats: a row says "a run on Tuesdays". A person's
-- plan and workouts go with them. Distances are hundredths of a mile and
-- weights tenths of a pound, so nothing is a float.
CREATE TABLE fitness_plan_days (
    person_id BIGINT NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    weekday   INT    NOT NULL CHECK (weekday BETWEEN 1 AND 7),
    kind      TEXT   NOT NULL CHECK (kind IN ('run', 'lift')),
    PRIMARY KEY (person_id, weekday, kind)
);

CREATE TABLE fitness_workouts (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    person_id      BIGINT      NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    day            DATE        NOT NULL,
    kind           TEXT        NOT NULL CHECK (kind IN ('run', 'lift')),
    title          TEXT        NOT NULL CHECK (length(title) <= 60),
    hundredth_miles INT        NULL CHECK (hundredth_miles BETWEEN 1 AND 10000),
    seconds        INT         NULL CHECK (seconds BETWEEN 1 AND 172800),
    created_at     TIMESTAMPTZ NOT NULL,
    CHECK (
        (kind = 'run' AND hundredth_miles IS NOT NULL AND seconds IS NOT NULL)
        OR (kind = 'lift' AND hundredth_miles IS NULL AND seconds IS NULL)
    )
);
CREATE INDEX fitness_workouts_person_day_idx ON fitness_workouts (person_id, day);

CREATE TABLE fitness_splits (
    workout_id BIGINT NOT NULL REFERENCES fitness_workouts (id) ON DELETE CASCADE,
    mile       INT    NOT NULL CHECK (mile BETWEEN 1 AND 100),
    seconds    INT    NOT NULL CHECK (seconds BETWEEN 1 AND 7200),
    PRIMARY KEY (workout_id, mile)
);

CREATE TABLE fitness_sets (
    workout_id BIGINT   NOT NULL REFERENCES fitness_workouts (id) ON DELETE CASCADE,
    lift_order INT      NOT NULL CHECK (lift_order BETWEEN 1 AND 20),
    lift       TEXT     NOT NULL CHECK (length(lift) BETWEEN 1 AND 40),
    set_no     INT      NOT NULL CHECK (set_no BETWEEN 1 AND 20),
    reps       INT      NOT NULL CHECK (reps BETWEEN 1 AND 100),
    tenth_lb   INT      NOT NULL CHECK (tenth_lb BETWEEN 0 AND 30000),
    PRIMARY KEY (workout_id, lift_order, set_no)
);

-- +goose Down
DROP TABLE fitness_sets;
DROP TABLE fitness_splits;
DROP TABLE fitness_workouts;
DROP TABLE fitness_plan_days;
