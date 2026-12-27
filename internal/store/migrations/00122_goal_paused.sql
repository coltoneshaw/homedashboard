-- A pause a parent sets on a goal: the day it began and who set it. The
-- goal is judged as of that day, takes no entries and is not read until a
-- parent resumes it; the days between are written as a paused gap then.
-- A closed goal is never paused: closing ends the pause first.

-- +goose Up
ALTER TABLE goals
  ADD COLUMN paused_on DATE NULL,
  ADD COLUMN paused_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
  ADD CONSTRAINT goals_paused_by_needs_day CHECK (paused_by_id IS NULL OR paused_on IS NOT NULL),
  ADD CONSTRAINT goals_paused_is_open CHECK (paused_on IS NULL OR closed_on IS NULL);

-- +goose Down
ALTER TABLE goals
  DROP CONSTRAINT goals_paused_is_open,
  DROP CONSTRAINT goals_paused_by_needs_day,
  DROP COLUMN paused_by_id,
  DROP COLUMN paused_on;
