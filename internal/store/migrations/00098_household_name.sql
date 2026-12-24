-- The household's name, set by a parent in Admin: the sign-in screen says
-- whose wall it is. Empty until it is set. Kept clean by the API; the schema
-- holds the length and the trim.

-- +goose Up
ALTER TABLE household_settings
    ADD COLUMN household_name TEXT NOT NULL DEFAULT ''
        CONSTRAINT household_name_clean CHECK (household_name = btrim(household_name) AND char_length(household_name) <= 40);

-- +goose Down
ALTER TABLE household_settings
    DROP COLUMN household_name;
