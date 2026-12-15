-- The log: what the dashboard did on its own, for Admin. Any module writes
-- to it through kit.Record; the first to do so is the platform's own reading
-- of outside systems, whose table this takes the place of.
--
-- facts are the few labelled values worth a column on a screen ("Fetched",
-- "12"); steps are what it did in order (the calls it made), each with how
-- it was answered. Neither holds a secret.

-- +goose Up
DROP TABLE integration_runs;

CREATE TABLE log_entries (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    module     TEXT        NOT NULL CHECK (module ~ '^[a-z][a-z0-9]{0,29}$'),
    -- What sort of thing it was, in the module's own word: "sync", "check".
    kind       TEXT        NOT NULL CHECK (kind ~ '^[a-z][a-z0-9_]{0,39}$'),
    -- Which of them, when there are several: an integration's key.
    subject    TEXT        NOT NULL CHECK (length(subject) <= 120),
    title      TEXT        NOT NULL CHECK (length(title) BETWEEN 1 AND 160),
    is_ok      BOOLEAN     NOT NULL,
    -- Routine: it worked and nothing came of it. Admin leaves these out
    -- until asked.
    is_quiet   BOOLEAN     NOT NULL,
    detail     TEXT        NOT NULL CHECK (length(detail) <= 300),
    person_id  BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    started_at TIMESTAMPTZ NOT NULL,
    took_ms    BIGINT      NOT NULL CHECK (took_ms >= 0),
    facts      JSONB       NOT NULL CHECK (jsonb_typeof(facts) = 'array' AND pg_column_size(facts) <= 4096),
    steps      JSONB       NOT NULL CHECK (jsonb_typeof(steps) = 'array' AND pg_column_size(steps) <= 65536)
);
CREATE INDEX log_entries_module_idx ON log_entries (module, id);
CREATE INDEX log_entries_started_idx ON log_entries (started_at);

-- Which of someone's accounts a connection is, as the system names it: an
-- email address. Learnt when it is read, so a parent can tell two apart.
ALTER TABLE integration_accounts ADD COLUMN label TEXT NOT NULL DEFAULT '' CHECK (length(label) <= 200);

-- +goose Down
ALTER TABLE integration_accounts DROP COLUMN label;
DROP TABLE log_entries;

CREATE TABLE integration_runs (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    integration_key TEXT        NOT NULL CHECK (integration_key ~ '^[a-z][a-z0-9_]{0,39}$'),
    account_id      BIGINT      NULL REFERENCES integration_accounts (id) ON DELETE SET NULL,
    cause           TEXT        NOT NULL CHECK (cause IN ('timer', 'manual', 'check')),
    started_at      TIMESTAMPTZ NOT NULL,
    finished_at     TIMESTAMPTZ NOT NULL,
    failure         TEXT        NOT NULL CHECK (length(failure) <= 300),
    fetched         INT         NOT NULL CHECK (fetched >= 0),
    changed         INT         NOT NULL CHECK (changed >= 0)
);
CREATE INDEX integration_runs_recent_idx ON integration_runs (integration_key, id);
