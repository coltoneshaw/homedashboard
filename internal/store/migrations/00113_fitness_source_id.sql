-- +goose Up
-- Fitness: one id for a workout that came from outside, in place of the Strava
-- activity's number, and 'health' as a source. On a strava or hand row the id
-- is a Strava activity's (a hand row that matched one took its id); on a
-- health row it is the id the phone gave. The same id from the same source is
-- kept once for a person, and a Strava id once for the whole family, since two
-- people may share a Strava account.
DROP INDEX fitness_workouts_strava_key;
ALTER TABLE fitness_workouts
    DROP CONSTRAINT fitness_workouts_strava_check,
    DROP CONSTRAINT fitness_workouts_seeded_check,
    DROP CONSTRAINT fitness_workouts_source_check;
ALTER TABLE fitness_workouts RENAME COLUMN strava_activity TO source_id;
ALTER TABLE fitness_workouts
    ALTER COLUMN source_id TYPE TEXT,
    ADD CONSTRAINT fitness_workouts_source_check CHECK (source IN ('hand', 'strava', 'health')),
    ADD CONSTRAINT fitness_workouts_source_id_check CHECK (char_length(source_id) BETWEEN 1 AND 100),
    ADD CONSTRAINT fitness_workouts_outside_check CHECK (source = 'hand' OR source_id IS NOT NULL),
    ADD CONSTRAINT fitness_workouts_seeded_check CHECK (NOT seeded OR (source = 'hand' AND source_id IS NULL));
CREATE UNIQUE INDEX fitness_workouts_source_key ON fitness_workouts (person_id, source, source_id) WHERE source_id IS NOT NULL;
CREATE UNIQUE INDEX fitness_workouts_strava_key ON fitness_workouts (source_id) WHERE source <> 'health' AND source_id IS NOT NULL;

-- +goose Down
-- A health workout stays, as one typed by hand: the old column holds a Strava
-- number only.
DROP INDEX fitness_workouts_strava_key;
DROP INDEX fitness_workouts_source_key;
ALTER TABLE fitness_workouts
    DROP CONSTRAINT fitness_workouts_seeded_check,
    DROP CONSTRAINT fitness_workouts_outside_check,
    DROP CONSTRAINT fitness_workouts_source_id_check,
    DROP CONSTRAINT fitness_workouts_source_check;
UPDATE fitness_workouts SET source = 'hand', source_id = NULL WHERE source = 'health';
ALTER TABLE fitness_workouts RENAME COLUMN source_id TO strava_activity;
ALTER TABLE fitness_workouts
    ALTER COLUMN strava_activity TYPE BIGINT USING strava_activity::bigint,
    ADD CONSTRAINT fitness_workouts_source_check CHECK (source IN ('hand', 'strava')),
    ADD CONSTRAINT fitness_workouts_strava_check CHECK (source <> 'strava' OR strava_activity IS NOT NULL),
    ADD CONSTRAINT fitness_workouts_seeded_check CHECK (NOT seeded OR (source = 'hand' AND strava_activity IS NULL));
CREATE UNIQUE INDEX fitness_workouts_strava_key ON fitness_workouts (strava_activity) WHERE strava_activity IS NOT NULL;
