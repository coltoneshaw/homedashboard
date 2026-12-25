-- The first-time setup code and its guess counts, kept in Postgres so every
-- copy of the server agrees: one copy prints the code and any copy redeems it,
-- and wrong guesses on any copy add up to one cap. The code is a hash, never
-- the code. setup_codes holds at most one row. setup_misses is one address
-- (an IPv6 address folded to its /64) and its wrong guesses in a window.

-- +goose Up
CREATE TABLE setup_codes (
    id          SMALLINT    PRIMARY KEY DEFAULT 1 CONSTRAINT setup_codes_one CHECK (id = 1),
    code_hash   BYTEA       NOT NULL CHECK (octet_length(code_hash) = 32),
    issued_at   TIMESTAMPTZ NOT NULL,
    expires_at  TIMESTAMPTZ NOT NULL,
    -- a code that took too many wrong guesses stays dead until it lapses
    dead        BOOLEAN     NOT NULL DEFAULT FALSE,
    wrong       INT         NOT NULL DEFAULT 0 CHECK (wrong >= 0),
    wrong_pins  INT         NOT NULL DEFAULT 0 CHECK (wrong_pins >= 0),
    CHECK (expires_at > issued_at)
);

CREATE TABLE setup_misses (
    address       TEXT        PRIMARY KEY CHECK (length(address) BETWEEN 1 AND 45),
    failures      INT         NOT NULL CHECK (failures >= 0),
    began_at          TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE setup_misses;
DROP TABLE setup_codes;
