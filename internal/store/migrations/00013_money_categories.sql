-- The budget's categories as the budget app (YNAB) has them, month by
-- month: what was set aside and what has been spent. Amounts are whole
-- milliunits, as the budget app sends them. They are kept so that shares
-- and limits can be worked out; no amount is ever sent to a screen.

-- +goose Up
CREATE TABLE money_categories (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- The budget app's own id for the category.
    outside_ref    TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 100),
    -- The first day of the month the numbers are for.
    month          DATE        NOT NULL CHECK (EXTRACT(DAY FROM month) = 1),
    group_name     TEXT        NOT NULL CHECK (length(group_name) <= 120),
    name           TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    hidden         BOOLEAN     NOT NULL,
    budgeted_milli BIGINT      NOT NULL,
    spent_milli    BIGINT      NOT NULL,
    sort_order     INT         NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX money_categories_month_key ON money_categories (month, outside_ref);

-- +goose Down
DROP TABLE money_categories;
