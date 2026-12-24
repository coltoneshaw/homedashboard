-- +goose Up
-- Money: what came in each month the budget is read for, as the budget app
-- counts it (YNAB's income: money in to be assigned, never a transfer). One
-- row a month, written with that month's categories and forgotten with them.
CREATE TABLE money_income (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- The first day of the month the income is for.
    month        DATE        NOT NULL CHECK (EXTRACT(DAY FROM month) = 1),
    income_milli BIGINT      NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL,
    updated_at   TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX money_income_month_key ON money_income (month);

-- +goose Down
DROP TABLE money_income;
