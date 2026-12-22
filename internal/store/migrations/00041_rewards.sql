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

-- +goose Down
DROP TABLE rewards;
