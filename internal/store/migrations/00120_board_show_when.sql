-- +goose Up
-- A tile may show only when a number another module offers passes a test
-- (store.ShowWhen). Null is a tile that always shows. The server checks the
-- shape and who may read the number; the schema keeps it an object and small.
ALTER TABLE board_items ADD COLUMN show_when JSONB;
ALTER TABLE board_items ADD CONSTRAINT board_items_show_when_check
    CHECK (show_when IS NULL OR (jsonb_typeof(show_when) = 'object' AND pg_column_size(show_when) <= 2048));

-- +goose Down
ALTER TABLE board_items DROP CONSTRAINT board_items_show_when_check;
ALTER TABLE board_items DROP COLUMN show_when;
