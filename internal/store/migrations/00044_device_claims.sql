-- A screen that is not enrolled asks for a short claim code and holds a long
-- secret. A parent types the code; the secret is what lets that browser take
-- the device. Only hashes are kept. claim_throttle counts a parent's wrong
-- codes.

-- +goose Up
CREATE TABLE device_claims (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code_hash   TEXT        NOT NULL UNIQUE CHECK (length(code_hash) = 64),
    secret_hash TEXT        NOT NULL UNIQUE CHECK (length(secret_hash) = 64),
    asked_from  INET        NOT NULL,
    -- "Chrome on Android", never the raw User-Agent
    asked_with  TEXT        NOT NULL CHECK (length(asked_with) BETWEEN 1 AND 60),
    created_at  TIMESTAMPTZ NOT NULL,
    expires_at  TIMESTAMPTZ NOT NULL CHECK (expires_at > created_at),
    claimed_by_id BIGINT      REFERENCES people (id) ON DELETE CASCADE,
    claimed_at  TIMESTAMPTZ,
    device_id   BIGINT      REFERENCES devices (id) ON DELETE CASCADE,
    finished_at TIMESTAMPTZ,
    -- claimed means all three, or none
    CHECK ((claimed_by_id IS NULL) = (claimed_at IS NULL) AND (claimed_at IS NULL) = (device_id IS NULL)),
    -- finished only after claimed
    CHECK (finished_at IS NULL OR claimed_at IS NOT NULL)
);
CREATE INDEX device_claims_from_idx ON device_claims (asked_from, expires_at);
CREATE INDEX device_claims_expires_idx ON device_claims (expires_at);

CREATE TABLE claim_throttle (
    person_id    BIGINT      PRIMARY KEY REFERENCES people (id) ON DELETE CASCADE,
    failures     INT         NOT NULL CHECK (failures >= 0),
    started_at   TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE claim_throttle;
DROP TABLE device_claims;
