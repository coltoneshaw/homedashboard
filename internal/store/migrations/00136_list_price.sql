-- Placeholder number: the lead gives the final one at opening.
-- A list row may carry a price in whole cents (price_cents), 0 a real
-- price, nil none. A list says whether its rows carry one (uses_price).

-- +goose Up
ALTER TABLE lists ADD COLUMN uses_price BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE list_items ADD COLUMN price_cents BIGINT NULL CHECK (price_cents BETWEEN 0 AND 99999999);

-- +goose Down
ALTER TABLE list_items DROP COLUMN price_cents;
ALTER TABLE lists DROP COLUMN uses_price;
