-- +goose Up
-- A live session is a lift or a run. A run is one set with its time and its
-- distance; a run's time can be longer than a held plank.
ALTER TABLE fitness_sessions
    ADD COLUMN kind TEXT NOT NULL DEFAULT 'lift' CHECK (kind IN ('lift', 'run'));
ALTER TABLE fitness_session_sets
    ADD COLUMN hundredth_miles INT NULL CHECK (hundredth_miles BETWEEN 1 AND 10000),
    ADD CONSTRAINT fitness_session_sets_distance_timed_check CHECK (hundredth_miles IS NULL OR reps IS NULL),
    DROP CONSTRAINT fitness_session_sets_seconds_check,
    ADD CONSTRAINT fitness_session_sets_seconds_check CHECK (seconds BETWEEN 1 AND 86400);

-- +goose Down
DELETE FROM fitness_sessions WHERE kind = 'run';
DELETE FROM fitness_session_sets WHERE seconds > 3600;
ALTER TABLE fitness_session_sets
    DROP CONSTRAINT fitness_session_sets_seconds_check,
    ADD CONSTRAINT fitness_session_sets_seconds_check CHECK (seconds BETWEEN 1 AND 3600),
    DROP CONSTRAINT fitness_session_sets_distance_timed_check,
    DROP COLUMN hundredth_miles;
ALTER TABLE fitness_sessions DROP COLUMN kind;
