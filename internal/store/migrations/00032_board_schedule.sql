-- +goose Up
-- When a tile, or a whole board, shows: seven masks of hours, Monday first,
-- and what to do while it is off. Null is always shown, as every row was.
ALTER TABLE board_items ADD COLUMN schedule JSONB;
ALTER TABLE boards ADD COLUMN schedule JSONB;

-- +goose Down
ALTER TABLE boards DROP COLUMN schedule;
ALTER TABLE board_items DROP COLUMN schedule;
