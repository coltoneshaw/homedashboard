-- +goose Up
-- One offer bound to one goal: which offer, what a parent picked, from
-- which day it reads and how the last read went. Fed entries point at it.
CREATE TABLE goal_sources (
  id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  goal_id      BIGINT NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
  offer_key    TEXT NOT NULL CHECK (offer_key ~ '^[a-z][a-z0-9_]{1,30}\.[a-z][a-z0-9_]{1,30}$'),
  module       TEXT NOT NULL CHECK (module ~ '^[a-z][a-z0-9]{0,29}$'),   -- the module id, as log_entries.module
  picked       JSONB NOT NULL DEFAULT '{}'      -- what the parent picked, by field key. Never a secret or an amount
               CHECK (jsonb_typeof(picked) = 'object' AND pg_column_size(picked) <= 4096),
  reads_from   DATE NOT NULL,                   -- the first day it supplies
  ended_on     DATE NULL,                       -- ended, never deleted: its entries point at it
  state        TEXT NOT NULL DEFAULT 'ok' CHECK (state IN ('ok','partial','missing')),
  state_detail TEXT NOT NULL DEFAULT '' CHECK (char_length(state_detail) <= 200),
               -- a sentence with counts and no names
  paused_on    DATE NULL,                       -- the day reads stopped because the module was off or the offer gone
  last_read_at TIMESTAMPTZ NULL,
  created_at   TIMESTAMPTZ NOT NULL,
  updated_at   TIMESTAMPTZ NOT NULL,
  CONSTRAINT goal_sources_id_goal_key UNIQUE (id, goal_id),
  CONSTRAINT goal_sources_ended_check CHECK (ended_on >= reads_from),
  CONSTRAINT goal_sources_module_key_check CHECK (split_part(offer_key, '.', 1) = module)
);
CREATE UNIQUE INDEX goal_sources_live_key ON goal_sources (goal_id) WHERE ended_on IS NULL;
CREATE INDEX goal_sources_module_idx ON goal_sources (module) WHERE ended_on IS NULL;

ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_origin_check;
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_origin_check
  CHECK (origin IN ('hand','todo','reset','source'));
ALTER TABLE goal_entries ADD COLUMN source_id BIGINT NULL;
ALTER TABLE goal_entries ADD COLUMN source_ref TEXT NOT NULL DEFAULT ''
  CONSTRAINT goal_entries_source_ref_check CHECK (char_length(source_ref) <= 120);
ALTER TABLE goal_entries ADD COLUMN superseded_by_id BIGINT NULL
  CONSTRAINT goal_entries_superseded_by_fkey REFERENCES goal_entries (id) ON DELETE SET NULL;
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_source_fkey
  FOREIGN KEY (source_id, goal_id) REFERENCES goal_sources (id, goal_id);
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_source_check
  CHECK ((origin = 'source') = (source_id IS NOT NULL));
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_source_ref_set_check
  CHECK ((origin = 'source') = (source_ref <> ''));
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_fed_by_nobody_check
  CHECK (origin <> 'source' OR recorded_by_id IS NULL);
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_superseded_check
  CHECK (superseded_by_id IS NULL OR (voided_at IS NOT NULL AND origin <> 'source'));
CREATE UNIQUE INDEX goal_entries_source_ref_key ON goal_entries (source_id, track_id, source_ref)
  WHERE source_id IS NOT NULL AND voided_at IS NULL;
CREATE UNIQUE INDEX goal_entries_superseded_once_key ON goal_entries (superseded_by_id)
  WHERE superseded_by_id IS NOT NULL;

-- +goose Down
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_superseded_check;
  -- first: it requires a superseded entry to be voided, and the next statement un-voids them
UPDATE goal_entries SET voided_at = NULL WHERE superseded_by_id IS NOT NULL;   -- hand entries come back
DROP INDEX goal_entries_superseded_once_key;
DROP INDEX goal_entries_source_ref_key;
ALTER TABLE goal_entries DROP COLUMN superseded_by_id;
DELETE FROM goal_entries WHERE origin = 'source';   -- before the narrower CHECK comes back
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_fed_by_nobody_check;
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_source_ref_set_check;
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_source_check;
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_source_fkey;
ALTER TABLE goal_entries DROP COLUMN source_ref;
ALTER TABLE goal_entries DROP COLUMN source_id;
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_origin_check;
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_origin_check
  CHECK (origin IN ('hand','todo','reset'));
DROP TABLE goal_sources;
