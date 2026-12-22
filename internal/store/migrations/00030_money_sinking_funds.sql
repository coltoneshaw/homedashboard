-- A sinking fund is money set aside in a category for something that comes
-- less often than every month (the escrow, Christmas, a yearly bill): it
-- builds up and is not this month's spending money. The budget app says how
-- often each target falls due (target_every_months), which is how one is
-- known; and a parent can say of any category that it builds up or that it
-- is for spending (money_category_kinds), whatever its target says.

-- +goose Up
-- How many months apart a category's target falls due: 1 for every month
-- or more often, 12 for a year, 0 when it does not repeat or the app does
-- not say.
ALTER TABLE money_categories
    ADD COLUMN target_every_months INTEGER NOT NULL DEFAULT 0
        CHECK (target_every_months BETWEEN 0 AND 120);

-- What a parent says a category is, by the app's own id for it; a category
-- with no row is what its target makes it.
CREATE TABLE money_category_kinds (
    outside_ref TEXT        PRIMARY KEY CHECK (length(outside_ref) BETWEEN 1 AND 100),
    kind        TEXT        NOT NULL CHECK (kind IN ('spending', 'building')),
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE money_category_kinds;
ALTER TABLE money_categories DROP COLUMN target_every_months;
