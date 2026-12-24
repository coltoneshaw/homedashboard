-- +goose Up
-- A workout keeps a note, and a set may be held for seconds in place of reps
-- (a plank). A weight of 0 is body weight and was always allowed.
ALTER TABLE fitness_workouts
    ADD COLUMN note TEXT NOT NULL DEFAULT '' CHECK (length(note) <= 500);

ALTER TABLE fitness_sets
    ALTER COLUMN reps DROP NOT NULL,
    ADD COLUMN seconds INT NULL CHECK (seconds BETWEEN 1 AND 3600),
    ADD CONSTRAINT fitness_sets_reps_or_seconds_check CHECK ((reps IS NULL) <> (seconds IS NULL));

-- +goose Down
-- Down removes timed sets and notes.
DELETE FROM fitness_sets WHERE reps IS NULL;
ALTER TABLE fitness_sets
    DROP CONSTRAINT fitness_sets_reps_or_seconds_check,
    DROP COLUMN seconds,
    ALTER COLUMN reps SET NOT NULL;
ALTER TABLE fitness_workouts DROP COLUMN note;
