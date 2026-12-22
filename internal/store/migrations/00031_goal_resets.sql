-- +goose Up
-- Goals, phase 6: the weekly reset (internal/year). A reset is one row per
-- week's Monday, saved by upsert: nothing "starts" one. A check-in is one
-- note on a goal at one reset, and its track rows hold what each track showed
-- when the note was first saved. They are a record of what the family saw;
-- scoring never reads them. docs/goals/architecture/02-model.md section 13.5.
CREATE TABLE goal_resets (
  id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  week_monday DATE NOT NULL CHECK (EXTRACT(ISODOW FROM week_monday) = 1),
  finished_at TIMESTAMPTZ NULL,
  created_at  TIMESTAMPTZ NOT NULL,
  updated_at  TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_resets_week_key UNIQUE (week_monday)
);

CREATE TABLE goal_checkins (               -- what was said about a goal at one reset
  id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  reset_id   BIGINT NOT NULL REFERENCES goal_resets (id) ON DELETE CASCADE,
  goal_id    BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  note       TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 300),
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_checkins_reset_goal_key UNIQUE (reset_id, goal_id)
);

CREATE TABLE goal_checkin_tracks (         -- what each track showed when the note was first saved; never changed
  checkin_id   BIGINT NOT NULL REFERENCES goal_checkins (id) ON DELETE CASCADE,
  track_id     BIGINT NOT NULL REFERENCES goal_tracks (id) ON DELETE CASCADE,
  health_seen  TEXT NOT NULL CHECK (health_seen IN ('on_track','push','behind','over','none')),
  percent_seen SMALLINT NULL CHECK (percent_seen BETWEEN 0 AND 100),
  created_at   TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (checkin_id, track_id)
);

-- +goose Down
DROP TABLE goal_checkin_tracks;
DROP TABLE goal_checkins;
DROP TABLE goal_resets;
