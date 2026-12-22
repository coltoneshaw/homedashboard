-- +goose Up
-- Goals: containers, goals, who each is for, the numbers scored (tracks), a
-- list's steps, and the entries every track is scored from. Nothing computed
-- is stored. docs/goals/architecture/02-model.md section 13.3 is the design;
-- every table-level CHECK is named so a refusal says which rule it broke.
CREATE TABLE goal_containers (
  id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  parent_container_id BIGINT NULL REFERENCES goal_containers (id),
                      -- NULL: a top container. No ON DELETE: a container that holds a container cannot be deleted
  depth               SMALLINT NOT NULL CHECK (depth BETWEEN 1 AND 4),
  name                TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
  note                TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 2000),
  start_on            DATE NULL,           -- information only
  end_on              DATE NULL,
  sort_order          INT NOT NULL DEFAULT 0,
  put_away_on         DATE NULL,           -- what is inside is put away because this is; nothing inside is stamped
  created_at          TIMESTAMPTZ NOT NULL,
  updated_at          TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_containers_top_check CHECK ((parent_container_id IS NULL) = (depth = 1)),
  CONSTRAINT goal_containers_not_own_parent_check CHECK (parent_container_id IS NULL OR parent_container_id <> id),
  CONSTRAINT goal_containers_dates_check CHECK (start_on IS NULL OR end_on IS NULL OR end_on >= start_on)
);
CREATE INDEX goal_containers_parent_idx ON goal_containers (parent_container_id, sort_order);

CREATE TABLE goals (
  id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  container_id   BIGINT NOT NULL REFERENCES goal_containers (id),
                 -- No ON DELETE: a container that holds a goal cannot be deleted

  title       TEXT NOT NULL CHECK (char_length(title) BETWEEN 1 AND 80),
  short_title TEXT NOT NULL DEFAULT '' CHECK (char_length(short_title) <= 24),
  why         TEXT NOT NULL DEFAULT '' CHECK (char_length(why) <= 300),

  type_key      TEXT NOT NULL
                CHECK (type_key ~ '^[a-z][a-z0-9_]{1,30}(\.[a-z][a-z0-9_]{1,30})?$'),
                -- a built-in key has no dot; an offered key is "<module id>.<name>"
  shape         TEXT NOT NULL CHECK (shape IN ('total','level','steps','date')),
  direction     TEXT NULL CHECK (direction IN ('at_least','at_most')),      -- total only
  aggregate     TEXT NULL CHECK (aggregate IN ('latest','best')),           -- level only
  counting      TEXT NULL CHECK (counting IN ('sum','days')),               -- total only
  steps_ordered BOOLEAN NOT NULL DEFAULT false,
  unit_kind     TEXT NOT NULL CHECK (unit_kind IN ('none','count','distance','weight','duration','money','percent')),
  unit_label    TEXT NOT NULL DEFAULT '' CHECK (char_length(unit_label) <= 16),
  decimals      SMALLINT NOT NULL DEFAULT 0 CHECK (decimals BETWEEN 0 AND 2),
  step_milli    BIGINT NOT NULL DEFAULT 1000 CHECK (step_milli > 0),

  frame         TEXT NOT NULL CHECK (frame IN ('by_date','year','repeating','open')),
  start_on      DATE NOT NULL,
  due_on        DATE NULL,       -- the end date
  period        TEXT NULL CHECK (period IN ('day','week','month','year')),
  weekdays      SMALLINT NULL CHECK (weekdays BETWEEN 1 AND 127),
                -- a bit mask: Monday 1, Tuesday 2, Wednesday 4 ... Sunday 64
  rhythm        TEXT NULL CHECK (rhythm IN ('each','day','week','month','quarter','year','whole')),

  audience   TEXT NOT NULL CHECK (audience IN ('people','household')),
  tracking   TEXT NOT NULL CHECK (tracking IN ('shared','each')),
  is_catch_up BOOLEAN NOT NULL DEFAULT false,   -- off unless a parent turns it on

  closed_on  DATE NULL,
  outcome    TEXT NULL CHECK (outcome IN ('reached','missed','dropped','replaced')),
  continues_goal_id BIGINT NULL REFERENCES goals (id),
             -- the goal this one repeats or replaces. No ON DELETE: a goal another continues cannot be deleted
  continues_kind TEXT NULL CHECK (continues_kind IN ('repeat','replacement')),
  streak_from_on DATE NULL,   -- set by "Start the streak again"
  archived_at   TIMESTAMPTZ NULL,
  created_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
  created_at    TIMESTAMPTZ NOT NULL,
  updated_at    TIMESTAMPTZ NOT NULL,

  CONSTRAINT goals_total_direction_check CHECK ((shape = 'total') = (direction IS NOT NULL)),
  CONSTRAINT goals_total_counting_check CHECK ((shape = 'total') = (counting IS NOT NULL)),
  CONSTRAINT goals_level_aggregate_check CHECK ((shape = 'level') = (aggregate IS NOT NULL)),
  CONSTRAINT goals_steps_ordered_check CHECK (NOT steps_ordered OR shape = 'steps'),
  CONSTRAINT goals_unit_check CHECK ((unit_kind = 'none') = (shape IN ('steps','date'))),
  CONSTRAINT goals_repeating_period_check CHECK ((frame = 'repeating') = (period IS NOT NULL)),
  CONSTRAINT goals_repeats_total_check CHECK (frame <> 'repeating' OR shape = 'total'),
  CONSTRAINT goals_date_rhythm_check CHECK ((shape = 'date') = (rhythm IS NULL)),
  CONSTRAINT goals_rhythm_within_period_check CHECK (rhythm IS NULL OR period IS NULL OR rhythm = 'each' OR
         array_position(ARRAY['day','week','month','quarter','year'], rhythm)
           <= array_position(ARRAY['day','week','month','quarter','year'], period)),
  CONSTRAINT goals_whole_check CHECK (rhythm IS DISTINCT FROM 'whole' OR period IS NULL),
  CONSTRAINT goals_due_check CHECK (frame NOT IN ('by_date','year') OR due_on IS NOT NULL),
  CONSTRAINT goals_year_check CHECK (frame <> 'year' OR (EXTRACT(MONTH FROM due_on) = 12 AND EXTRACT(DAY FROM due_on) = 31)),
  CONSTRAINT goals_open_check CHECK (frame <> 'open' OR due_on IS NULL),
  CONSTRAINT goals_date_frame_check CHECK (shape <> 'date' OR frame = 'by_date'),
  CONSTRAINT goals_date_tracking_check CHECK (shape <> 'date' OR tracking = 'shared'),
  CONSTRAINT goals_dates_check CHECK (due_on IS NULL OR due_on >= start_on),
  CONSTRAINT goals_week_weekdays_check CHECK (weekdays IS NULL OR period = 'week'),
  CONSTRAINT goals_household_check CHECK (audience <> 'household' OR tracking = 'shared'),
  -- catch-up is for amounts only: never a count of days, a fixed-day habit or a cap
  CONSTRAINT goals_catch_up_check CHECK (NOT is_catch_up OR (counting = 'sum' AND direction = 'at_least'
                             AND frame = 'repeating' AND weekdays IS NULL)),
  CONSTRAINT goals_closed_outcome_check CHECK ((closed_on IS NULL) = (outcome IS NULL)),
  CONSTRAINT goals_continues_check CHECK ((continues_goal_id IS NULL) = (continues_kind IS NULL)),
  CONSTRAINT goals_not_own_continuation_check CHECK (continues_goal_id IS NULL OR continues_goal_id <> id)
);
-- a goal is continued by at most one live goal
CREATE UNIQUE INDEX goals_continued_once_key ON goals (continues_goal_id)
  WHERE continues_goal_id IS NOT NULL AND archived_at IS NULL;
CREATE INDEX goals_container_idx ON goals (container_id) WHERE archived_at IS NULL;
CREATE INDEX goals_life_idx ON goals (start_on, closed_on) WHERE archived_at IS NULL;   -- a range's overlap

CREATE TABLE goal_people (
  goal_id   BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  person_id BIGINT NOT NULL REFERENCES people (id),
            -- No ON DELETE: a person who is on a goal cannot be deleted; they are made inactive
  role      TEXT NOT NULL CHECK (role IN ('owner','support')),
  note      TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 120),
  left_on   DATE NULL,   -- set when the person is taken off the goal; the row stays
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (goal_id, person_id)
);
CREATE INDEX goal_people_person_idx ON goal_people (person_id) WHERE left_on IS NULL;

CREATE TABLE goal_tracks (
  id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id        BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  person_id      BIGINT NULL,     -- NULL: the goal's one shared or household number
  start_milli    BIGINT NULL,
  target_milli   BIGINT NULL,
  floor_milli    BIGINT NULL,
  sort_order     INT NOT NULL DEFAULT 0,
  ended_on       DATE NULL,       -- the person left, or a tracking change put this track away; entries are kept
  created_at     TIMESTAMPTZ NOT NULL,
  updated_at     TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_tracks_id_goal_key UNIQUE (id, goal_id),
  CONSTRAINT goal_tracks_person_fkey FOREIGN KEY (goal_id, person_id) REFERENCES goal_people (goal_id, person_id),
  CONSTRAINT goal_tracks_start_target_check CHECK (start_milli IS NULL OR target_milli IS NULL OR start_milli <> target_milli),
  -- one track per person per goal, and at most one with no person
  CONSTRAINT goal_tracks_goal_person_key UNIQUE NULLS NOT DISTINCT (goal_id, person_id)
);

CREATE TABLE goal_steps (
  id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id    BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  title      TEXT NOT NULL CHECK (char_length(title) BETWEEN 1 AND 120),
  sort_order INT NOT NULL DEFAULT 0,
  week_of    DATE NULL CHECK (week_of IS NULL OR EXTRACT(ISODOW FROM week_of) = 1),
  due_on     DATE NULL,
  is_gate    BOOLEAN NOT NULL DEFAULT false,   -- only a parent ticks it
  removed_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_steps_id_goal_key UNIQUE (id, goal_id)
);
CREATE INDEX goal_steps_goal_idx ON goal_steps (goal_id, sort_order) WHERE removed_at IS NULL;

CREATE TABLE goal_entries (               -- the only thing a track is scored from
  id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id        BIGINT NOT NULL,
  track_id       BIGINT NOT NULL,
  step_id        BIGINT NULL,
  on_date        DATE NOT NULL,
  value_milli    BIGINT NOT NULL,         -- total: an amount, or 1000 for a tick; level: a reading; steps: 1000
  person_id      BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
                 -- who did it. Always NULL on a household goal: the entry credits the household
  recorded_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
                 -- who entered it. The audit trail only; never credit
  origin         TEXT NOT NULL DEFAULT 'hand'
                 CONSTRAINT goal_entries_origin_check CHECK (origin IN ('hand','todo','reset')),
                 -- 'source' is added by 00032, with the columns it needs
  note           TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 200),
  detail         JSONB NOT NULL DEFAULT '{}'
                 CHECK (jsonb_typeof(detail) = 'object' AND pg_column_size(detail) <= 1024),  -- reps, minutes
  created_at     TIMESTAMPTZ NOT NULL,
  updated_at     TIMESTAMPTZ NOT NULL,
  voided_at      TIMESTAMPTZ NULL,        -- removed, or superseded; the row stays and is not scored
  CONSTRAINT goal_entries_track_fkey FOREIGN KEY (track_id, goal_id)
    REFERENCES goal_tracks (id, goal_id) ON DELETE CASCADE,
  CONSTRAINT goal_entries_step_fkey FOREIGN KEY (step_id, goal_id) REFERENCES goal_steps (id, goal_id),
  CONSTRAINT goal_entries_step_value_check CHECK (step_id IS NULL OR value_milli = 1000)
);
CREATE INDEX goal_entries_live_idx ON goal_entries (track_id, on_date) WHERE voided_at IS NULL;
CREATE UNIQUE INDEX goal_entries_step_once_key ON goal_entries (track_id, step_id)
  WHERE step_id IS NOT NULL AND voided_at IS NULL;

-- +goose Down
DROP TABLE goal_entries;
DROP TABLE goal_steps;
DROP TABLE goal_tracks;
DROP TABLE goal_people;
DROP TABLE goals;
DROP TABLE goal_containers;
