-- +goose Up
-- A person's colour is how the wall says whose something is, so no two
-- people share one.
ALTER TABLE people ADD CONSTRAINT people_color_key UNIQUE (color);

-- +goose Down
ALTER TABLE people DROP CONSTRAINT people_color_key;
