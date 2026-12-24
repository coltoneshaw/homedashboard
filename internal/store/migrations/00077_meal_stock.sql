-- +goose Up
-- Meals: what is in the house. One row per name (case and the space around it
-- ignored): adding the same name again adds to the count. A row at zero is
-- deleted, so count is always above 0. Stock is ours: the recipe sync never
-- reads or writes it.
CREATE TABLE meal_stock (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    place      TEXT        NOT NULL CHECK (place IN ('Freezer', 'Fridge', 'Pantry')),
    count      INT         NOT NULL CHECK (count BETWEEN 1 AND 999),
    is_meal    BOOLEAN     NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX meal_stock_name_key ON meal_stock (lower(btrim(name)));

-- +goose Down
DROP TABLE meal_stock;
