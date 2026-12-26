-- +goose Up
-- Who asked for a film is a person in the family, mapped from a Seerr user by
-- a parent. Seerr's own name for its user is no longer kept.
ALTER TABLE movie_seerr_films DROP COLUMN asked_by_name;

-- +goose Down
ALTER TABLE movie_seerr_films ADD COLUMN asked_by_name TEXT
    CHECK (asked_by_name IS NULL OR char_length(asked_by_name) BETWEEN 1 AND 100);
