-- PLACEHOLDER NUMBER: 00133 is main+1 today; the lead gives the real
-- number before the pull request opens.
--
-- A project may have no day, such as a room redo. Hours need a day. A
-- project's dinner keeps the night it was planned for (dinner_day), so a
-- project whose day moves later still says which night holds its dinner:
-- the dinner is a real row on the meal plan and stays where it is.

-- +goose Up
ALTER TABLE projects
    ALTER COLUMN day DROP NOT NULL,
    ADD CONSTRAINT projects_time_needs_day CHECK (day IS NOT NULL OR start_time IS NULL),
    ADD COLUMN dinner_day DATE NULL;

UPDATE projects SET dinner_day = day WHERE dinner IN ('planned', 'kept');

ALTER TABLE projects
    ADD CONSTRAINT projects_dinner_day CHECK ((dinner IN ('planned', 'kept')) = (dinner_day IS NOT NULL));

-- +goose Down
-- A project with no day takes the day it was made, as the column needs one.
UPDATE projects SET day = (created_at AT TIME ZONE 'UTC')::date WHERE day IS NULL;

ALTER TABLE projects
    DROP CONSTRAINT projects_dinner_day,
    DROP COLUMN dinner_day,
    DROP CONSTRAINT projects_time_needs_day,
    ALTER COLUMN day SET NOT NULL;
