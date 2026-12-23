-- +goose Up
-- The goal's entries in a date range, and the chores ticked on a day range.
CREATE INDEX goal_entries_goal_day_idx ON goal_entries (goal_id, on_date);
CREATE INDEX chore_ticks_ticked_on_idx ON chore_ticks (ticked_on);

-- +goose Down
DROP INDEX chore_ticks_ticked_on_idx;
DROP INDEX goal_entries_goal_day_idx;
