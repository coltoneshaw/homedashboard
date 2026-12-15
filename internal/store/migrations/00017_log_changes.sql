-- What a read of an outside system changed, thing by thing: the event that
-- was added, the category that was removed. Each is what was done, what kind
-- of thing it was, its name, and what it is in. Never an amount.

-- +goose Up
ALTER TABLE log_entries
    ADD COLUMN changes JSONB NOT NULL DEFAULT '[]'
        CHECK (jsonb_typeof(changes) = 'array' AND pg_column_size(changes) <= 65536);

-- +goose Down
ALTER TABLE log_entries DROP COLUMN changes;
