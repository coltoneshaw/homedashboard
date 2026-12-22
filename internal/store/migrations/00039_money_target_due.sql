-- The month a savings target is meant to be reached by, as the budget app
-- keeps it (a "balance by a date" target). Without it there is no due date,
-- no forecast of how late a goal runs and no pace a month needs. NULL for a
-- category whose target has no date.

-- +goose Up
ALTER TABLE money_categories ADD COLUMN target_due DATE;

-- +goose Down
ALTER TABLE money_categories DROP COLUMN target_due;
