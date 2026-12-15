-- What a parent has set for one module, as one JSON object the module owns:
-- the store a week of groceries is bought at, how many stars a spin costs.
-- It is for configuration that does not deserve a table of its own. The
-- module reads it back through its own parser, so the shape is the module's
-- business and the schema only insists it is an object of a sane size.

-- +goose Up
CREATE TABLE module_settings (
    module_id  TEXT        PRIMARY KEY CHECK (module_id ~ '^[a-z][a-z0-9]{0,29}$'),
    settings   JSONB       NOT NULL CHECK (jsonb_typeof(settings) = 'object' AND pg_column_size(settings) <= 16384),
    updated_at TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE module_settings;
