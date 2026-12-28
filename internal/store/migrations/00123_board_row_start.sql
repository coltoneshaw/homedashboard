-- +goose Up
-- A tile may begin a row of its own (wire BoardItem.isRowStart). False is a
-- tile packed after the one before it, as every layout was before this.
ALTER TABLE board_items ADD COLUMN starts_row BOOLEAN NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE board_items DROP COLUMN starts_row;
