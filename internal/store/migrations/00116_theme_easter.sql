-- +goose Up
-- A run is either two days of the year or two offsets from Easter Sunday.
ALTER TABLE theme_runs
    ADD COLUMN kind TEXT NOT NULL DEFAULT 'dates' CHECK (kind IN ('dates', 'easter')),
    ADD COLUMN from_days SMALLINT NULL CHECK (from_days BETWEEN -60 AND 60),
    ADD COLUMN to_days SMALLINT NULL CHECK (to_days BETWEEN -60 AND 60),
    ALTER COLUMN from_month DROP NOT NULL,
    ALTER COLUMN from_day DROP NOT NULL,
    ALTER COLUMN to_month DROP NOT NULL,
    ALTER COLUMN to_day DROP NOT NULL,
    ADD CONSTRAINT theme_runs_kind_columns CHECK (
        (kind = 'dates'
            AND num_nulls(from_month, from_day, to_month, to_day) = 0
            AND num_nonnulls(from_days, to_days) = 0)
        OR (kind = 'easter'
            AND num_nulls(from_days, to_days) = 0
            AND num_nonnulls(from_month, from_day, to_month, to_day) = 0
            AND from_days <= to_days)
    );

-- +goose Down
-- A run by Easter cannot be said as dates, so it goes.
DELETE FROM theme_runs WHERE kind = 'easter';
ALTER TABLE theme_runs
    DROP CONSTRAINT theme_runs_kind_columns,
    DROP COLUMN kind,
    DROP COLUMN from_days,
    DROP COLUMN to_days,
    ALTER COLUMN from_month SET NOT NULL,
    ALTER COLUMN from_day SET NOT NULL,
    ALTER COLUMN to_month SET NOT NULL,
    ALTER COLUMN to_day SET NOT NULL;
