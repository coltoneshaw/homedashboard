-- The fetch log: every attempt to reach an outside system, with how it went
-- and how much it brought. Admin shows the recent ones; old ones are pruned
-- as new ones are written. failures counts the attempts in a row that have
-- failed, so "it has been down since Tuesday" does not need the log.

-- +goose Up
ALTER TABLE integrations ADD COLUMN failures INT NOT NULL DEFAULT 0 CHECK (failures >= 0);

CREATE TABLE integration_runs (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    integration_key TEXT        NOT NULL CHECK (integration_key ~ '^[a-z][a-z0-9_]{0,39}$'),
    -- Whose connection it was, for a system each person authorizes. The log
    -- outlives the connection.
    account_id      BIGINT      NULL REFERENCES integration_accounts (id) ON DELETE SET NULL,
    cause           TEXT        NOT NULL CHECK (cause IN ('timer', 'manual', 'check')),
    started_at      TIMESTAMPTZ NOT NULL,
    finished_at     TIMESTAMPTZ NOT NULL,
    -- Why it failed in a sentence fit for Admin, '' when it did not.
    failure         TEXT        NOT NULL CHECK (length(failure) <= 300),
    fetched         INT         NOT NULL CHECK (fetched >= 0),
    changed         INT         NOT NULL CHECK (changed >= 0)
);
CREATE INDEX integration_runs_recent_idx ON integration_runs (integration_key, id);

-- +goose Down
DROP TABLE integration_runs;
ALTER TABLE integrations DROP COLUMN failures;
