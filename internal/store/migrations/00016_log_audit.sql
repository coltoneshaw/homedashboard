-- The log becomes one standard record for everything the dashboard does:
-- a change made through the API, a read of an outside system, a module's own
-- work. Each has a level, a code from a fixed list when it did not work, who
-- did it and from where, and the error as it was.

-- +goose Up
ALTER TABLE log_entries
    ADD COLUMN level           TEXT   NOT NULL DEFAULT 'info' CHECK (level IN ('debug', 'info', 'warn', 'error')),
    -- Why it did not work, in one word from the list in docs/api.md. '' when it did.
    ADD COLUMN code            TEXT   NOT NULL DEFAULT '' CHECK (code = '' OR code ~ '^[a-z][a-z_]{0,39}$'),
    -- The error as it was, for a parent. Never a secret: queries are cut from it.
    ADD COLUMN error           TEXT   NOT NULL DEFAULT '' CHECK (length(error) <= 600),
    -- What kind of doing it was: a request, a read of an outside system, a module's own work.
    ADD COLUMN source          TEXT   NOT NULL DEFAULT 'service' CHECK (source IN ('api', 'sync', 'service')),
    -- Who did it. person_id stays whose thing it was about.
    ADD COLUMN actor           TEXT   NOT NULL DEFAULT 'system'
        CHECK (actor IN ('system', 'person', 'device', 'token', 'anonymous')),
    ADD COLUMN actor_person_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
    ADD COLUMN actor_device_id BIGINT NULL REFERENCES devices (id) ON DELETE SET NULL,
    ADD COLUMN ip              TEXT   NOT NULL DEFAULT '' CHECK (length(ip) <= 64),
    ADD COLUMN request_id      TEXT   NOT NULL DEFAULT '' CHECK (length(request_id) <= 40);

UPDATE log_entries
SET level  = CASE WHEN NOT is_ok THEN 'error' WHEN is_quiet THEN 'debug' ELSE 'info' END,
    code   = CASE WHEN is_ok THEN '' ELSE 'internal' END,
    source = 'sync';

ALTER TABLE log_entries DROP COLUMN is_ok, DROP COLUMN is_quiet;
ALTER TABLE log_entries ADD CONSTRAINT log_entries_code_when_it_failed CHECK ((code = '') = (level IN ('debug', 'info')));
-- A request's kind is its operation id, which has hyphens.
ALTER TABLE log_entries DROP CONSTRAINT log_entries_kind_check;
ALTER TABLE log_entries ADD CONSTRAINT log_entries_kind_check CHECK (kind ~ '^[a-z][a-z0-9_-]{0,59}$');
CREATE INDEX log_entries_level_idx ON log_entries (level, id);
CREATE INDEX log_entries_actor_person_idx ON log_entries (actor_person_id);
CREATE INDEX log_entries_actor_device_idx ON log_entries (actor_device_id);

-- +goose Down
DROP INDEX log_entries_actor_device_idx;
DROP INDEX log_entries_actor_person_idx;
DROP INDEX log_entries_level_idx;
DELETE FROM log_entries WHERE kind !~ '^[a-z][a-z0-9_]{0,39}$';
ALTER TABLE log_entries DROP CONSTRAINT log_entries_kind_check;
ALTER TABLE log_entries ADD CONSTRAINT log_entries_kind_check CHECK (kind ~ '^[a-z][a-z0-9_]{0,39}$');
ALTER TABLE log_entries DROP CONSTRAINT log_entries_code_when_it_failed;
ALTER TABLE log_entries
    ADD COLUMN is_ok    BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN is_quiet BOOLEAN NOT NULL DEFAULT false;
UPDATE log_entries SET is_ok = level IN ('debug', 'info'), is_quiet = level = 'debug';
ALTER TABLE log_entries ALTER COLUMN is_ok DROP DEFAULT, ALTER COLUMN is_quiet DROP DEFAULT;
ALTER TABLE log_entries
    DROP COLUMN request_id, DROP COLUMN ip, DROP COLUMN actor_device_id, DROP COLUMN actor_person_id,
    DROP COLUMN actor, DROP COLUMN source, DROP COLUMN error, DROP COLUMN code, DROP COLUMN level;
