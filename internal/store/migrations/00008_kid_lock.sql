-- Kid lock: a screen a parent has locked still shows everything, and takes
-- no change without a parent's PIN. It is kept against the device, so a
-- reload or a restart of the wall does not undo it.

-- +goose Up
ALTER TABLE devices ADD COLUMN locked_at TIMESTAMPTZ NULL;

-- +goose Down
ALTER TABLE devices DROP COLUMN locked_at;
