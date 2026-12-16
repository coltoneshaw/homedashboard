-- +goose Up
-- A person arranges their own page (the board me.<id>) unless a parent has
-- locked it. Nobody starts locked.
ALTER TABLE people ADD COLUMN board_locked BOOLEAN NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE people DROP COLUMN board_locked;
