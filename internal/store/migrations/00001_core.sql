-- The household itself: its settings, the people in it, the screens that may
-- show it, and how each of them proves who they are.
--
-- Every timestamp default is a fallback for the rows a migration inserts. The
-- store binds the time on every write (it holds the clock), so a fixed clock
-- and the database never disagree.

-- +goose Up
CREATE TABLE household_settings (
    id            SMALLINT    PRIMARY KEY CHECK (id = 1),
    timezone      TEXT        NOT NULL DEFAULT 'America/Chicago' CHECK (length(timezone) BETWEEN 1 AND 64),
    -- ISO weekday: 1 is Monday, 7 is Sunday.
    reset_weekday SMALLINT    NOT NULL DEFAULT 7 CHECK (reset_weekday BETWEEN 1 AND 7),
    dinner_time   TIME        NOT NULL DEFAULT '18:00',
    idle_seconds  INT         NOT NULL DEFAULT 90 CHECK (idle_seconds BETWEEN 15 AND 3600),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO household_settings (id) VALUES (1);

CREATE TABLE people (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        TEXT        NOT NULL UNIQUE CHECK (length(name) BETWEEN 1 AND 40),
    initial     TEXT        NOT NULL CHECK (length(initial) BETWEEN 1 AND 2),
    color       TEXT        NOT NULL CHECK (color ~ '^#[0-9a-f]{6}$'),
    role        TEXT        NOT NULL CHECK (role IN ('parent', 'kid')),
    birthday    DATE        NULL,
    sso_subject TEXT        NULL UNIQUE CHECK (length(sso_subject) BETWEEN 1 AND 120),
    pin_hash    TEXT        NULL,
    sort_order  INT         NOT NULL DEFAULT 0,
    active      BOOLEAN     NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE devices (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name         TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    kind         TEXT        NOT NULL CHECK (kind IN ('wall', 'browser')),
    token_hash   TEXT        NOT NULL UNIQUE,
    -- NULL uses the household value.
    idle_seconds INT         NULL CHECK (idle_seconds BETWEEN 15 AND 3600),
    layout_mode  TEXT        NOT NULL DEFAULT 'auto' CHECK (layout_mode IN ('auto', 'canvas', 'stack')),
    color_scheme TEXT        NOT NULL DEFAULT 'auto' CHECK (color_scheme IN ('auto', 'light', 'dark')),
    last_seen_at TIMESTAMPTZ NULL,
    revoked_at   TIMESTAMPTZ NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Revoking is soft, so a revoked "Living room wall" must not block a new one.
CREATE UNIQUE INDEX devices_name_live_key ON devices (name) WHERE revoked_at IS NULL;

CREATE TABLE pin_sessions (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    token_hash   TEXT        NOT NULL UNIQUE,
    device_id    BIGINT      NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    person_id    BIGINT      NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL,
    ended_at     TIMESTAMPTZ NULL,
    CHECK (expires_at > created_at)
);

CREATE INDEX pin_sessions_device_open_idx ON pin_sessions (device_id) WHERE ended_at IS NULL;

CREATE TABLE pin_throttle (
    person_id    BIGINT      NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    device_id    BIGINT      NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    failures     INT         NOT NULL DEFAULT 0 CHECK (failures >= 0),
    locked_until TIMESTAMPTZ NULL,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (person_id, device_id)
);

CREATE TABLE api_tokens (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name         TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
    token_hash   TEXT        NOT NULL UNIQUE,
    scope        TEXT        NOT NULL CHECK (scope IN ('read', 'write', 'admin')),
    last_used_at TIMESTAMPTZ NULL,
    revoked_at   TIMESTAMPTZ NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX api_tokens_name_live_key ON api_tokens (name) WHERE revoked_at IS NULL;

CREATE TABLE worker_state (
    name        TEXT        PRIMARY KEY,
    last_run_at TIMESTAMPTZ NOT NULL,
    data        JSONB       NOT NULL DEFAULT '{}'
);

-- +goose Down
DROP TABLE worker_state;
DROP TABLE api_tokens;
DROP TABLE pin_throttle;
DROP TABLE pin_sessions;
DROP TABLE devices;
DROP TABLE people;
DROP TABLE household_settings;
