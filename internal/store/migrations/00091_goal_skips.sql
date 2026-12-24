-- +goose Up
-- A window of one goal that is not time for it: a parent's skip of one
-- window, for one person on the goal or everyone on it, or a gap Goals
-- writes when a module it reads could not answer (paused). Added or
-- removed, never changed. Time away is Chores' trips, read through
-- home.ChoreSource, and has no row here.
CREATE TABLE goal_skips (
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id       BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  person_id     BIGINT NULL REFERENCES people (id) ON DELETE CASCADE,  -- NULL: everyone on the goal
  from_on       DATE NOT NULL,
  to_on         DATE NOT NULL,
  kind          TEXT NOT NULL DEFAULT 'skip' CHECK (kind IN ('skip','paused')),
  reason        TEXT NOT NULL DEFAULT '' CHECK (char_length(reason) <= 80),
  created_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
  created_at    TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_skips_days_check CHECK (to_on >= from_on),
  CONSTRAINT goal_skips_paused_check CHECK (kind <> 'paused' OR (created_by_id IS NULL AND person_id IS NULL))
);
-- One skip of one window for one person, or for everyone, on a goal.
CREATE UNIQUE INDEX goal_skips_window_key ON goal_skips (goal_id, COALESCE(person_id, 0), from_on, to_on)
  WHERE kind = 'skip';
CREATE INDEX goal_skips_goal_idx ON goal_skips (goal_id, from_on);

-- +goose Down
DROP TABLE goal_skips;
