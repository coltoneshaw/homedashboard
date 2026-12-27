-- +goose Up
-- When a source's numbers were last current, while the outside system they
-- come from is not answering (home.GoalAnswer.AsOf), and that system's own
-- name for a parent's sentence. Null is numbers that are current.
ALTER TABLE goal_sources ADD COLUMN current_at TIMESTAMPTZ;
ALTER TABLE goal_sources ADD COLUMN current_from TEXT NOT NULL DEFAULT ''
    CHECK (char_length(current_from) <= 80);

-- +goose Down
ALTER TABLE goal_sources DROP COLUMN current_from;
ALTER TABLE goal_sources DROP COLUMN current_at;
