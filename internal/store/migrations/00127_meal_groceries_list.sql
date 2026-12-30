-- +goose Up
-- Meals: the grocery list moves onto the platform's lists (docs/lists.md).
-- The one list of kind meals.groceries is made here, always, so it is there
-- before the app starts and in every database a test migrates. A kind that
-- declares itself single (home.ListKind Single) makes its list is_single,
-- and the index holds one open is_single list per kind; meals finds it by
-- its kind.
-- It has no rule of its own: its kind is open, so everyone sees it as the
-- grocery list always was seen, until a parent closes it. Every item moves
-- with its id order, who added and ticked it and when: the store becomes the
-- label, the date the day, and the recipe the ref (its id as text).
ALTER TABLE lists ADD COLUMN is_single BOOLEAN NOT NULL DEFAULT false;
CREATE UNIQUE INDEX lists_single_key ON lists (kind) WHERE is_single AND archived_at IS NULL;

INSERT INTO lists (name, kind, who_adds, uses_note, uses_amount, uses_label, uses_day, uses_person, ticks, is_single, created_at)
SELECT 'Groceries', 'meals.groceries', 'anyone', true, true, true, true, false, true, true, now()
WHERE NOT EXISTS (SELECT 1 FROM lists WHERE kind = 'meals.groceries' AND archived_at IS NULL);

INSERT INTO list_items (list_id, name, note, quantity_milli, unit, label, day, ref, merges, added_by_id, ticked_at, ticked_by_id, created_at)
SELECT l.id, g.name, g.note, g.quantity_milli, g.unit, g.store, g.for_date, COALESCE(g.recipe_id::text, ''), true,
       g.added_by_id, g.ticked_at, CASE WHEN g.ticked_at IS NULL THEN NULL ELSE g.ticked_by_id END, g.created_at
FROM grocery_items g, lists l
WHERE l.kind = 'meals.groceries' AND l.archived_at IS NULL
ORDER BY g.id;

DROP TABLE grocery_items;

-- +goose Down
CREATE TABLE grocery_items (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name           TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    quantity_milli BIGINT      NULL CHECK (quantity_milli > 0 AND quantity_milli <= 1000000000),
    unit           TEXT        NOT NULL DEFAULT '' CHECK (char_length(unit) <= 20),
    store          TEXT        NOT NULL DEFAULT '' CHECK (char_length(store) <= 40),
    note           TEXT        NOT NULL DEFAULT '' CHECK (char_length(note) <= 200),
    recipe_id      BIGINT      NULL REFERENCES meal_recipes (id) ON DELETE SET NULL,
    for_date       DATE        NULL,
    added_by_id    BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    ticked_at      TIMESTAMPTZ NULL,
    ticked_by_id   BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    created_at     TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX grocery_items_open_key ON grocery_items (lower(btrim(name)), lower(btrim(unit))) WHERE ticked_at IS NULL;
CREATE INDEX grocery_items_for_date_idx ON grocery_items (for_date) WHERE ticked_at IS NULL AND for_date IS NOT NULL;
CREATE INDEX grocery_items_ticked_idx ON grocery_items (ticked_at) WHERE ticked_at IS NOT NULL;

-- A name the list allowed past 80 is cut; two open items that become one
-- name keep the first.
INSERT INTO grocery_items (name, quantity_milli, unit, store, note, recipe_id, for_date, added_by_id, ticked_at, ticked_by_id, created_at)
SELECT btrim(left(i.name, 80)), i.quantity_milli, i.unit, i.label, i.note, r.id, i.day, i.added_by_id, i.ticked_at, i.ticked_by_id, i.created_at
FROM list_items i
JOIN lists l ON l.id = i.list_id AND l.kind = 'meals.groceries' AND l.archived_at IS NULL
LEFT JOIN meal_recipes r ON r.id = CASE WHEN i.ref ~ '^[0-9]{1,18}$' THEN i.ref::bigint END
WHERE btrim(left(i.name, 80)) <> ''
ORDER BY i.id
ON CONFLICT DO NOTHING;

DELETE FROM visibility_rules WHERE thing IN (SELECT 'lists.' || id FROM lists WHERE kind = 'meals.groceries');
DELETE FROM lists WHERE kind = 'meals.groceries';
DROP INDEX lists_single_key;
ALTER TABLE lists DROP COLUMN is_single;
