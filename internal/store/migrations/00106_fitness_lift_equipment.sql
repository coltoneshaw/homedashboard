-- What a regular lift is done with, so the lift tile can draw the plates for a
-- barbell. Rows already kept say 'other': nobody labelled them, and plates are
-- never drawn for a row nobody labelled.

-- +goose Up
ALTER TABLE fitness_regular_lifts
    ADD COLUMN equipment TEXT NOT NULL DEFAULT 'other'
        CHECK (equipment IN ('barbell', 'dumbbell', 'other'));

-- +goose Down
ALTER TABLE fitness_regular_lifts DROP COLUMN equipment;
