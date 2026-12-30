-- A template a parent saved from a project keeps the tiles its board had:
-- a JSON array of at most 30 tiles, each a widget, a size and settings with
-- the old project's own values taken out. A built-in template has none; the
-- screen places its starting tiles by its key.

-- +goose Up
ALTER TABLE project_templates
    ADD COLUMN tiles JSONB NOT NULL DEFAULT '[]' CHECK (
        jsonb_typeof(tiles) = 'array' AND jsonb_array_length(tiles) <= 30
    ),
    ADD CHECK (key IS NULL OR tiles = '[]');

-- +goose Down
ALTER TABLE project_templates DROP COLUMN tiles;
