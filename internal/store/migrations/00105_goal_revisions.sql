-- +goose Up
-- A dated edit to what a goal is judged by. From effective_on the field holds
-- the value the goal has now, and before it the old one kept here, so a week
-- already gone is still judged by what was true in it. Only a target, a floor
-- or a rhythm is written so far (the scoring kernel reads more).
CREATE TABLE goal_revisions (
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id       BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  track_id      BIGINT NULL,  -- the number a target or floor belongs to; NULL for the goal itself
  effective_on  DATE NOT NULL,
  field         TEXT NOT NULL CHECK (field IN ('target_milli','floor_milli','rhythm')),
  old_text      TEXT NULL,    -- rhythm
  old_milli     BIGINT NULL,  -- target, floor
  old_is_empty  BOOLEAN NOT NULL DEFAULT false,  -- the target or floor was not set before
  created_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
  created_at    TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_revisions_track_fkey FOREIGN KEY (track_id, goal_id)
    REFERENCES goal_tracks (id, goal_id) ON DELETE CASCADE,
  CONSTRAINT goal_revisions_shape_check CHECK (
    (field = 'rhythm' AND track_id IS NULL AND old_text IS NOT NULL AND old_milli IS NULL AND NOT old_is_empty)
    OR (field IN ('target_milli','floor_milli') AND track_id IS NOT NULL AND old_text IS NULL
        AND (old_is_empty = (old_milli IS NULL))))
);
CREATE INDEX goal_revisions_goal_idx ON goal_revisions (goal_id, effective_on, id);

-- +goose Down
DROP TABLE goal_revisions;
