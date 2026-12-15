-- People's own connections to an outside system that each of them
-- authorizes for themselves (Google): one row per person per integration.
--
-- The refresh token is the one secret the server has to write while it is
-- running, so it is kept here, sealed with a key that is only in the
-- server's environment (INTEGRATIONS_SEAL_KEY). The access token it buys is
-- never kept. integration_authorizations holds the questions that are out:
-- a parent was sent to the system and has not come back yet.

-- +goose Up
CREATE TABLE integration_accounts (
    id                   BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    integration_key      TEXT        NOT NULL CHECK (integration_key ~ '^[a-z][a-z0-9_]{0,39}$'),
    person_id            BIGINT      NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    refresh_token_sealed TEXT        NOT NULL CHECK (length(refresh_token_sealed) BETWEEN 1 AND 8192),
    -- What was granted, joined by spaces, so a build that asks for more can
    -- tell that this person has to connect again.
    scopes               TEXT        NOT NULL CHECK (length(scopes) <= 2000),
    authorized_at        TIMESTAMPTZ NOT NULL,
    checked_at           TIMESTAMPTZ,
    ok_at                TIMESTAMPTZ,
    failure              TEXT        NOT NULL CHECK (length(failure) <= 300),
    failures             INT         NOT NULL DEFAULT 0 CHECK (failures >= 0),
    created_at           TIMESTAMPTZ NOT NULL,
    updated_at           TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX integration_accounts_person_key ON integration_accounts (integration_key, person_id);

CREATE TABLE integration_authorizations (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    integration_key TEXT        NOT NULL CHECK (integration_key ~ '^[a-z][a-z0-9_]{0,39}$'),
    person_id       BIGINT      NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    state_hash      TEXT        NOT NULL,
    valid_until     TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX integration_authorizations_state_key ON integration_authorizations (state_hash);

-- +goose Down
DROP TABLE integration_authorizations;
DROP TABLE integration_accounts;
