-- +goose Up
-- Tasks: when a task was ticked, kept apart from updated_at so a later change
-- to the row can never move it. Rows already ticked take updated_at as their
-- done_at: the best there is, and right, because a ticked task cannot be edited.
-- A tick sets both together or neither.
ALTER TABLE tasks ADD COLUMN done_at TIMESTAMPTZ NULL;
UPDATE tasks SET done_at = updated_at WHERE done_on IS NOT NULL;
ALTER TABLE tasks ADD CONSTRAINT tasks_done_at_check CHECK ((done_at IS NULL) = (done_on IS NULL));

-- +goose Down
ALTER TABLE tasks DROP CONSTRAINT tasks_done_at_check;
ALTER TABLE tasks DROP COLUMN done_at;
