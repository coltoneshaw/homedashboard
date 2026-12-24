-- +goose Up
-- A third kind of workout, "other": a name and its minutes (kept in seconds,
-- like a run's time), with no miles and no sets. It may stand in for the
-- planned session of its day, which only an other may do.
ALTER TABLE fitness_workouts
    DROP CONSTRAINT fitness_workouts_kind_check,
    DROP CONSTRAINT fitness_workouts_check,
    ADD COLUMN counts_toward_plan BOOLEAN NOT NULL DEFAULT false,
    ADD CONSTRAINT fitness_workouts_kind_check CHECK (kind IN ('run', 'lift', 'other')),
    ADD CONSTRAINT fitness_workouts_check CHECK (
        (kind = 'run' AND hundredth_miles IS NOT NULL AND seconds IS NOT NULL)
        OR (kind = 'lift' AND hundredth_miles IS NULL AND seconds IS NULL)
        OR (kind = 'other' AND hundredth_miles IS NULL AND seconds IS NOT NULL AND regular_id IS NULL AND title <> '')
    ),
    ADD CONSTRAINT fitness_workouts_counts_check CHECK (kind = 'other' OR NOT counts_toward_plan);

-- +goose Down
-- Down removes the other sessions and whether they count toward the plan.
DELETE FROM fitness_workouts WHERE kind = 'other';
ALTER TABLE fitness_workouts
    DROP CONSTRAINT fitness_workouts_counts_check,
    DROP CONSTRAINT fitness_workouts_check,
    DROP CONSTRAINT fitness_workouts_kind_check,
    DROP COLUMN counts_toward_plan,
    ADD CONSTRAINT fitness_workouts_kind_check CHECK (kind IN ('run', 'lift')),
    ADD CONSTRAINT fitness_workouts_check CHECK (
        (kind = 'run' AND hundredth_miles IS NOT NULL AND seconds IS NOT NULL)
        OR (kind = 'lift' AND hundredth_miles IS NULL AND seconds IS NULL)
    );
