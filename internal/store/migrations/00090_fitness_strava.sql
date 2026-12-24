-- +goose Up
-- Fitness: where a workout came from. A person types most of them (hand);
-- Strava's are read by a sync. A hand workout that matches a Strava activity
-- stays hand and takes its id, so the sync does not add the activity again.
-- A seeded workout is sample content that a person's first real sync removes.
ALTER TABLE fitness_workouts
    ADD COLUMN source    TEXT    NOT NULL DEFAULT 'hand' CHECK (source IN ('hand', 'strava')),
    ADD COLUMN strava_activity BIGINT  NULL,
    ADD COLUMN seeded    BOOLEAN NOT NULL DEFAULT FALSE,
    ADD CONSTRAINT fitness_workouts_strava_check CHECK (source <> 'strava' OR strava_activity IS NOT NULL),
    ADD CONSTRAINT fitness_workouts_seeded_check CHECK (NOT seeded OR (source = 'hand' AND strava_activity IS NULL));
CREATE UNIQUE INDEX fitness_workouts_strava_key ON fitness_workouts (strava_activity) WHERE strava_activity IS NOT NULL;

-- +goose Down
DROP INDEX fitness_workouts_strava_key;
ALTER TABLE fitness_workouts
    DROP CONSTRAINT fitness_workouts_seeded_check,
    DROP CONSTRAINT fitness_workouts_strava_check,
    DROP COLUMN seeded,
    DROP COLUMN strava_activity,
    DROP COLUMN source;
