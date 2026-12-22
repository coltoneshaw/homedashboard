-- +goose Up
-- Goals, phase 5: the dated changes to a goal (goal_revisions), the days that
-- are not time (goal_skips: a skipped window, time away, a pause) and the
-- record of every edit to an entry (goal_entry_edits). The three tables are
-- docs/goals/architecture/02-model.md section 13.4, with every table-level
-- CHECK named so a refusal says which rule it broke.
--
-- The last part of the file closes three holes 00029 left to the code that
-- writes the rows (review of #24): a container's depth against its parent's,
-- a live track's person against the goal's tracking, and an entry's person
-- against its track's person.
CREATE TABLE goal_revisions (              -- written once, never changed
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id       BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  track_id      BIGINT NULL,          -- set for a change of one track's number; NULL for the goal
  field         TEXT NOT NULL CHECK (field IN ('target_milli','start_milli','floor_milli','start_on','due_on',
                                               'period','weekdays','frame','rhythm','is_catch_up',
                                               'type_key','tracking','container_id')),
  old_milli     BIGINT NULL,          -- target_milli, start_milli, floor_milli
  new_milli     BIGINT NULL,
  old_mask      SMALLINT NULL CHECK (old_mask BETWEEN 1 AND 127),   -- weekdays
  new_mask      SMALLINT NULL CHECK (new_mask BETWEEN 1 AND 127),
  old_date      DATE NULL,            -- start_on, due_on
  new_date      DATE NULL,
  old_text      TEXT NULL CHECK (char_length(old_text) <= 64),      -- period, frame, rhythm, is_catch_up, type_key, tracking
  new_text      TEXT NULL CHECK (char_length(new_text) <= 64),
  old_container_id BIGINT NULL REFERENCES goal_containers (id),
                   -- No ON DELETE: a container a revision names cannot be deleted
  new_container_id BIGINT NULL REFERENCES goal_containers (id),
  effective_on  DATE NOT NULL,        -- the day it takes effect
  reason        TEXT NOT NULL CHECK (char_length(reason) BETWEEN 1 AND 300),
  changed_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
  created_at    TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_revisions_track_fkey FOREIGN KEY (track_id, goal_id)
    REFERENCES goal_tracks (id, goal_id) ON DELETE CASCADE,
  -- each old/new pair is set only on the fields it belongs to
  CONSTRAINT goal_revisions_milli_check CHECK (num_nonnulls(old_milli, new_milli) = 0
    OR field IN ('target_milli','start_milli','floor_milli')),
  CONSTRAINT goal_revisions_mask_check CHECK (num_nonnulls(old_mask, new_mask) = 0 OR field = 'weekdays'),
  CONSTRAINT goal_revisions_date_check CHECK (num_nonnulls(old_date, new_date) = 0 OR field IN ('start_on','due_on')),
  CONSTRAINT goal_revisions_text_check CHECK (num_nonnulls(old_text, new_text) = 0
    OR field IN ('period','frame','rhythm','is_catch_up','type_key','tracking')),
  CONSTRAINT goal_revisions_container_check CHECK ((field = 'container_id')
    = (num_nonnulls(old_container_id, new_container_id) = 2)),
  -- a word-valued field holds a listed word on both sides (a period alone may be NULL: it was not repeating)
  CONSTRAINT goal_revisions_rhythm_check CHECK (field <> 'rhythm'
    OR (coalesce(old_text IN ('each','day','week','month','quarter','year','whole'), false)
        AND coalesce(new_text IN ('each','day','week','month','quarter','year','whole'), false))),
  CONSTRAINT goal_revisions_period_check CHECK (field <> 'period'
    OR (coalesce(old_text, 'week') IN ('day','week','month','year')
        AND coalesce(new_text, 'week') IN ('day','week','month','year'))),
  CONSTRAINT goal_revisions_frame_check CHECK (field <> 'frame'
    OR (coalesce(old_text IN ('by_date','year','repeating','open'), false)
        AND coalesce(new_text IN ('by_date','year','repeating','open'), false))),
  CONSTRAINT goal_revisions_catch_up_check CHECK (field <> 'is_catch_up'
    OR (coalesce(old_text IN ('on','off'), false) AND coalesce(new_text IN ('on','off'), false))),
  CONSTRAINT goal_revisions_tracking_check CHECK (field <> 'tracking'
    OR (coalesce(old_text IN ('shared','each'), false) AND coalesce(new_text IN ('shared','each'), false))),
  CONSTRAINT goal_revisions_type_key_check CHECK (field <> 'type_key'
    OR (coalesce(old_text ~ '^[a-z][a-z0-9_]{1,30}(\.[a-z][a-z0-9_]{1,30})?$', false)
        AND coalesce(new_text ~ '^[a-z][a-z0-9_]{1,30}(\.[a-z][a-z0-9_]{1,30})?$', false)))
);
CREATE INDEX goal_revisions_goal_idx ON goal_revisions (goal_id, effective_on, id);

CREATE TABLE goal_skips (                -- added or removed, never changed
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id       BIGINT NULL REFERENCES goals (id) ON DELETE CASCADE,    -- NULL: time away, every goal
  person_id     BIGINT NULL REFERENCES people (id) ON DELETE CASCADE,   -- NULL: everyone on the goal; for time away, the household
  from_on       DATE NOT NULL,
  to_on         DATE NOT NULL,
  kind          TEXT NOT NULL DEFAULT 'skip' CHECK (kind IN ('skip','away','paused')),
                -- 'skip': a parent skipped one window of one goal; from_on and to_on are the window
                -- 'away': time away for a person or the household; from_on and to_on as typed
                -- 'paused': written by Goals for a gap a module cannot answer for (phase 7)
  reason        TEXT NOT NULL DEFAULT '' CHECK (char_length(reason) <= 80),
  created_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
  created_at    TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_skips_range_check CHECK (to_on >= from_on),
  CONSTRAINT goal_skips_skip_goal_check CHECK (kind <> 'skip' OR goal_id IS NOT NULL),
  CONSTRAINT goal_skips_away_goal_check CHECK (kind <> 'away' OR goal_id IS NULL),
  CONSTRAINT goal_skips_paused_check CHECK (kind <> 'paused' OR (goal_id IS NOT NULL AND created_by_id IS NULL))
);
CREATE INDEX goal_skips_goal_idx ON goal_skips (goal_id, from_on);
CREATE INDEX goal_skips_away_idx ON goal_skips (from_on) WHERE goal_id IS NULL;

CREATE TABLE goal_entry_edits (            -- the record of every change to a hand entry; never changed
  id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  entry_id        BIGINT NOT NULL REFERENCES goal_entries (id) ON DELETE CASCADE,
  action          TEXT NOT NULL CHECK (action IN ('edit','remove','restore','supersede')),
  old_on_date     DATE NULL,           -- the four pairs are set for an edit and empty otherwise
  new_on_date     DATE NULL,
  old_value_milli BIGINT NULL,
  new_value_milli BIGINT NULL,
  old_note        TEXT NULL CHECK (char_length(old_note) <= 200),
  new_note        TEXT NULL CHECK (char_length(new_note) <= 200),
  old_detail      JSONB NULL CHECK (jsonb_typeof(old_detail) = 'object' AND pg_column_size(old_detail) <= 1024),
  new_detail      JSONB NULL CHECK (jsonb_typeof(new_detail) = 'object' AND pg_column_size(new_detail) <= 1024),
  changed_by_id   BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
                  -- NULL for a supersede, and for a restore a job made
  created_at      TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_entry_edits_shape_check CHECK (
    num_nonnulls(old_on_date, new_on_date, old_value_milli, new_value_milli,
                 old_note, new_note, old_detail, new_detail)
    = CASE WHEN action = 'edit' THEN 8 ELSE 0 END)
);
CREATE INDEX goal_entry_edits_entry_idx ON goal_entry_edits (entry_id, id);

-- Invariant 3 (container depth). A container is one deeper than its parent.
-- parent_depth_key is that depth worked out from the container's own, and the
-- foreign key makes the parent be a row of exactly that depth. A move renumbers
-- the container and everything under it in one UPDATE, so each row is checked
-- against its parent as the statement ends.
ALTER TABLE goal_containers
  ADD COLUMN parent_depth_key SMALLINT GENERATED ALWAYS AS (CASE WHEN depth > 1 THEN depth - 1 END) STORED,
  ADD CONSTRAINT goal_containers_id_depth_key UNIQUE (id, depth),
  ADD CONSTRAINT goal_containers_parent_depth_fkey FOREIGN KEY (parent_container_id, parent_depth_key)
    REFERENCES goal_containers (id, depth);

-- Invariant 2 (a track's person against the goal). A live track has no person
-- on a shared (and so a household) goal and has one on an each goal, and that
-- person is an owner who has not left. A track a tracking change put away
-- (ended_on set) keeps the shape it had, so it is not read. The rule spans two
-- tables and a track's life, so it is a deferred constraint trigger: a write
-- that adds the person, the track and the new tracking is judged when it ends.
-- +goose StatementBegin
CREATE FUNCTION goal_tracks_match_goal() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  gid BIGINT;
BEGIN
  IF TG_TABLE_NAME = 'goals' THEN
    gid := NEW.id;
  ELSE
    gid := NEW.goal_id;
  END IF;
  IF EXISTS (SELECT 1 FROM goal_tracks t JOIN goals g ON g.id = t.goal_id
             WHERE t.goal_id = gid AND t.ended_on IS NULL
               AND (g.tracking = 'shared') <> (t.person_id IS NULL)) THEN
    RAISE EXCEPTION 'goal_tracks_tracking_check: a live track''s person does not match the goal''s tracking'
      USING ERRCODE = 'check_violation', CONSTRAINT = 'goal_tracks_tracking_check';
  END IF;
  IF EXISTS (SELECT 1 FROM goal_tracks t JOIN goal_people p ON p.goal_id = t.goal_id AND p.person_id = t.person_id
             WHERE t.goal_id = gid AND t.ended_on IS NULL AND (p.role <> 'owner' OR p.left_on IS NOT NULL)) THEN
    RAISE EXCEPTION 'goal_tracks_owner_check: a live track''s person is not an owner who is still on the goal'
      USING ERRCODE = 'check_violation', CONSTRAINT = 'goal_tracks_owner_check';
  END IF;
  RETURN NULL;
END
$$;
-- +goose StatementEnd
CREATE CONSTRAINT TRIGGER goal_tracks_match_goal_trg AFTER INSERT OR UPDATE OF goal_id, person_id, ended_on
  ON goal_tracks DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION goal_tracks_match_goal();
CREATE CONSTRAINT TRIGGER goal_tracks_match_goal_trg AFTER UPDATE OF tracking, audience
  ON goals DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION goal_tracks_match_goal();
CREATE CONSTRAINT TRIGGER goal_tracks_match_goal_trg AFTER UPDATE OF role, left_on
  ON goal_people DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION goal_tracks_match_goal();

-- Invariant 1 (an entry's person against its track). An entry on a household
-- goal credits the household, so it has no person. On a person's own track the
-- entry is that person's. On a shared track it is the person who did it, who
-- is on the goal, or nobody. A BEFORE trigger, so a row is refused as it is
-- written, and a move of entries to another track (one UPDATE) is judged by
-- the track and person it ends with.
-- +goose StatementBegin
CREATE FUNCTION goal_entries_match_track() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  track_person BIGINT;
  track_goal   BIGINT;
  is_household BOOLEAN;
BEGIN
  SELECT t.person_id, t.goal_id, g.audience = 'household' INTO track_person, track_goal, is_household
  FROM goal_tracks t JOIN goals g ON g.id = t.goal_id WHERE t.id = NEW.track_id;
  IF NOT FOUND OR track_goal <> NEW.goal_id THEN
    RETURN NEW;   -- the track's own foreign key says no
  END IF;
  IF is_household AND NEW.person_id IS NOT NULL THEN
    RAISE EXCEPTION 'goal_entries_household_person_check: an entry on a household goal has no person'
      USING ERRCODE = 'check_violation', CONSTRAINT = 'goal_entries_household_person_check';
  END IF;
  IF track_person IS NOT NULL AND NEW.person_id IS DISTINCT FROM track_person THEN
    RAISE EXCEPTION 'goal_entries_track_person_check: an entry on a person''s track is that person''s'
      USING ERRCODE = 'check_violation', CONSTRAINT = 'goal_entries_track_person_check';
  END IF;
  IF track_person IS NULL AND NEW.person_id IS NOT NULL
     AND NOT EXISTS (SELECT 1 FROM goal_people p WHERE p.goal_id = NEW.goal_id AND p.person_id = NEW.person_id) THEN
    RAISE EXCEPTION 'goal_entries_person_on_goal_check: an entry''s person is on the goal'
      USING ERRCODE = 'check_violation', CONSTRAINT = 'goal_entries_person_on_goal_check';
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER goal_entries_match_track_trg BEFORE INSERT OR UPDATE OF goal_id, track_id, person_id
  ON goal_entries FOR EACH ROW EXECUTE FUNCTION goal_entries_match_track();

-- +goose Down
DROP TRIGGER goal_entries_match_track_trg ON goal_entries;
DROP FUNCTION goal_entries_match_track();
DROP TRIGGER goal_tracks_match_goal_trg ON goal_people;
DROP TRIGGER goal_tracks_match_goal_trg ON goals;
DROP TRIGGER goal_tracks_match_goal_trg ON goal_tracks;
DROP FUNCTION goal_tracks_match_goal();
ALTER TABLE goal_containers
  DROP CONSTRAINT goal_containers_parent_depth_fkey,
  DROP COLUMN parent_depth_key,
  DROP CONSTRAINT goal_containers_id_depth_key;
DROP TABLE goal_entry_edits;
DROP TABLE goal_skips;
DROP TABLE goal_revisions;
