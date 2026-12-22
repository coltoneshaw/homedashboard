-- +goose Up
-- Rewards: what the family can spend stars on. A reward is archived rather
-- than deleted, so what was already chosen keeps pointing at it. The spin is
-- not a row: its price is star_rules.spin_cost.
CREATE TABLE rewards (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title       TEXT        NOT NULL CHECK (char_length(title) BETWEEN 1 AND 40),
    detail      TEXT        NOT NULL DEFAULT '' CHECK (char_length(detail) <= 80),
    cost        INT         NOT NULL CHECK (cost BETWEEN 1 AND 500),
    is_on_wheel BOOLEAN     NOT NULL DEFAULT false,
    sort_order  INT         NOT NULL DEFAULT 0,
    archived_at TIMESTAMPTZ NULL,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL
);
CREATE INDEX rewards_active_idx ON rewards (sort_order, id) WHERE archived_at IS NULL;

-- A redemption is one reward chosen with stars, by buying it or by the spin.
-- person_id is whoever was signed in and may be empty. The star entry is the
-- spend; the refund entry is set when it is given back.
CREATE TABLE reward_redemptions (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind            TEXT        NOT NULL CHECK (kind IN ('buy', 'spin')),
    reward_id       BIGINT      NOT NULL REFERENCES rewards (id) ON DELETE RESTRICT,
    person_id       BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    cost            INT         NOT NULL CHECK (cost > 0),
    star_entry_id   BIGINT      NOT NULL UNIQUE REFERENCES star_ledger (id),
    refund_entry_id BIGINT      NULL UNIQUE REFERENCES star_ledger (id),
    created_at      TIMESTAMPTZ NOT NULL
);
CREATE INDEX reward_redemptions_created_idx ON reward_redemptions (created_at DESC);

-- +goose Down
DROP TABLE reward_redemptions;
DROP TABLE rewards;
