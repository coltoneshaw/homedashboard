-- A project's dinner: what came of asking Meals to plan the night of its day.
-- NULL is not asked for; 'planned' is a dinner the project planned; 'kept' a
-- night that already had one, left as it was; 'not_made' is Meals off or the
-- day past what Meals plans. The dinner itself is Meals' row and stays when
-- the project is put away.

-- +goose Up
ALTER TABLE projects
    ADD COLUMN dinner TEXT NULL CHECK (dinner IN ('planned', 'kept', 'not_made'));

-- +goose Down
ALTER TABLE projects DROP COLUMN dinner;
