-- A goal may set the words on its Log button and show it under the + on
-- the screen. An empty label means the button says Log.

-- +goose Up
ALTER TABLE goals
    ADD COLUMN log_label TEXT NOT NULL DEFAULT ''
        CHECK (char_length(log_label) <= 24 AND log_label = btrim(log_label)),
    ADD COLUMN is_under_plus BOOLEAN NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE goals DROP COLUMN is_under_plus, DROP COLUMN log_label;
