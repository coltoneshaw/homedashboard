-- Secrets a parent typed in Admin for an outside system: an API key or a
-- token. Each is sealed by the platform (internal/outside, Runtime.Seal)
-- under INTEGRATIONS_SEAL_KEY and bound to its integration and name, so a
-- value copied to another row does not open. No module reads this table, no
-- route returns a value, and a secret given in the environment wins over a
-- typed one.

-- +goose Up
CREATE TABLE integration_secrets (
    integration_key TEXT        NOT NULL CHECK (integration_key ~ '^[a-z][a-z0-9_]{0,39}$'),
    secret_name     TEXT        NOT NULL CHECK (secret_name ~ '^[A-Z][A-Z0-9_]{0,39}$'),
    sealed_value    TEXT        NOT NULL CHECK (length(sealed_value) BETWEEN 1 AND 8192),
    set_by_id       BIGINT      REFERENCES people (id) ON DELETE SET NULL,
    set_at          TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (integration_key, secret_name)
);

-- +goose Down
DROP TABLE integration_secrets;
