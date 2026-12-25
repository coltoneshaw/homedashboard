-- +goose Up
-- A warmup set is kept with the rest of a lift but counts for nothing:
-- not the weight lifted, not whether it went as planned, not the next load.
ALTER TABLE fitness_sets ADD COLUMN is_warmup BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE fitness_session_sets ADD COLUMN is_warmup BOOLEAN NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE fitness_session_sets DROP COLUMN is_warmup;
ALTER TABLE fitness_sets DROP COLUMN is_warmup;
