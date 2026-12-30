-- Lists: the platform's own list, which any module may use through kit.Lists
-- and nothing else reads by SQL (docs/lists.md). A list has a kind, a key a
-- module declares (home.ListKind) or the platform's own, and says which of
-- the fields a row may carry it uses. A person's list goes with the person,
-- as their to-dos do.
--
-- A row of a list whose kind merges carries merges = true, set by the kit:
-- such a list has one open row per name and unit (case and the space around
-- them ignored). The flag sits on the row so the unique index can read it,
-- and it follows the name when the name changes, which a stored key would not.

-- +goose Up
CREATE TABLE lists (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name          TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
    kind          TEXT        NOT NULL CHECK (kind ~ '^[a-z][a-z0-9]{0,29}\.[a-z][a-zA-Z0-9]{0,39}$'),
    person_id     BIGINT      NULL REFERENCES people (id) ON DELETE CASCADE,
    who_adds      TEXT        NOT NULL CHECK (who_adds IN ('anyone', 'signed_in', 'parents')),
    uses_note     BOOLEAN     NOT NULL,
    uses_amount   BOOLEAN     NOT NULL,
    uses_label    BOOLEAN     NOT NULL,
    uses_day      BOOLEAN     NOT NULL,
    uses_person   BOOLEAN     NOT NULL,
    ticks         BOOLEAN     NOT NULL,
    is_on_plus    BOOLEAN     NOT NULL DEFAULT false,
    has_page      BOOLEAN     NOT NULL DEFAULT false,
    sort_order    INT         NOT NULL DEFAULT 0,
    made_by_id    BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    archived_at   TIMESTAMPTZ NULL,
    created_at    TIMESTAMPTZ NOT NULL
);
CREATE INDEX lists_kind_idx ON lists (kind) WHERE archived_at IS NULL;

CREATE TABLE list_items (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    list_id        BIGINT      NOT NULL REFERENCES lists (id) ON DELETE CASCADE,
    name           TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    note           TEXT        NOT NULL DEFAULT '' CHECK (char_length(note) <= 200),
    quantity_milli BIGINT      NULL CHECK (quantity_milli > 0 AND quantity_milli <= 1000000000),
    unit           TEXT        NOT NULL DEFAULT '' CHECK (char_length(unit) <= 20),
    label          TEXT        NOT NULL DEFAULT '' CHECK (char_length(label) <= 40),
    day            DATE        NULL,
    person_id      BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    ref            TEXT        NOT NULL DEFAULT '' CHECK (char_length(ref) <= 80),
    merges         BOOLEAN     NOT NULL,
    added_by_id    BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    ticked_at      TIMESTAMPTZ NULL,
    ticked_by_id   BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    created_at     TIMESTAMPTZ NOT NULL,
    CHECK (ticked_by_id IS NULL OR ticked_at IS NOT NULL)
);
CREATE UNIQUE INDEX list_items_open_key ON list_items (list_id, lower(btrim(name)), lower(btrim(unit)))
    WHERE ticked_at IS NULL AND merges;
CREATE INDEX list_items_list_idx ON list_items (list_id, ticked_at);
CREATE INDEX list_items_person_idx ON list_items (person_id) WHERE person_id IS NOT NULL;

-- +goose Down
DROP TABLE list_items;
DROP TABLE lists;
