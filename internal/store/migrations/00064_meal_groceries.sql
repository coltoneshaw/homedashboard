-- +goose Up
-- Meals: the grocery list. One open item per name and unit (case and the space
-- around them ignored): adding the same thing again adds to the amount. A
-- ticked item stays for a while so it can be unticked, then goes. An item
-- keeps the recipe it came from and its own name, never an ingredient id. A
-- removed recipe or person leaves the item with none.
CREATE TABLE grocery_items (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name           TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    quantity_milli BIGINT      NULL CHECK (quantity_milli > 0 AND quantity_milli <= 1000000000),
    unit           TEXT        NOT NULL DEFAULT '' CHECK (char_length(unit) <= 20),
    store          TEXT        NOT NULL DEFAULT '' CHECK (char_length(store) <= 40),
    note           TEXT        NOT NULL DEFAULT '' CHECK (char_length(note) <= 200),
    recipe_id      BIGINT      NULL REFERENCES meal_recipes (id) ON DELETE SET NULL,
    for_date       DATE        NULL,
    added_by_id       BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    ticked_at      TIMESTAMPTZ NULL,
    ticked_by_id      BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    created_at     TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX grocery_items_open_key ON grocery_items (lower(btrim(name)), lower(btrim(unit))) WHERE ticked_at IS NULL;
CREATE INDEX grocery_items_for_date_idx ON grocery_items (for_date) WHERE ticked_at IS NULL AND for_date IS NOT NULL;
CREATE INDEX grocery_items_ticked_idx ON grocery_items (ticked_at) WHERE ticked_at IS NOT NULL;

-- +goose Down
DROP TABLE grocery_items;
