-- +goose Up
-- A fixed-day habit counts each time: weekdays go with a weekly period and the
-- rhythm 'each'. The old check only looked at the period. Rows that broke the
-- new rule are paced each, which is the only pace a fixed day can have.
UPDATE goals SET rhythm = 'each' WHERE weekdays IS NOT NULL AND rhythm IS DISTINCT FROM 'each';
ALTER TABLE goals
    DROP CONSTRAINT goals_week_weekdays_check,
    ADD CONSTRAINT goals_week_weekdays_check CHECK (weekdays IS NULL OR (period = 'week' AND rhythm = 'each'));

-- +goose Down
ALTER TABLE goals
    DROP CONSTRAINT goals_week_weekdays_check,
    ADD CONSTRAINT goals_week_weekdays_check CHECK (weekdays IS NULL OR period = 'week');
