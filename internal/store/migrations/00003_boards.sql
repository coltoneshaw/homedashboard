-- Boards: how the family has arranged each dashboard. A board is a list of
-- tiles in order; each tile names the widget that draws it, its shape in
-- cells, and whatever that widget keeps for it. A board with no row here has
-- never been arranged, and the screen shows its own starting layout.

-- +goose Up
CREATE TABLE boards (
    key        TEXT        PRIMARY KEY CHECK (key ~ '^[a-z0-9][a-z0-9._-]{0,63}$'),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE board_items (
    board_key TEXT     NOT NULL REFERENCES boards (key) ON DELETE CASCADE,
    position  INT      NOT NULL CHECK (position >= 0),
    -- Names the tile on its board: the widget's id, or the id of the one
    -- thing it shows ("goals.goal:g-camp").
    item_id   TEXT     NOT NULL CHECK (length(item_id) BETWEEN 1 AND 120),
    widget    TEXT     NOT NULL CHECK (widget ~ '^[a-z][a-z0-9]{0,29}\.[a-z][a-zA-Z0-9]{0,39}$'),
    cols      SMALLINT NOT NULL CHECK (cols IN (1, 2, 3, 4, 6)),
    rows      SMALLINT NOT NULL CHECK (rows BETWEEN 1 AND 3),
    -- The widget's own settings for this tile. The widget reads it back
    -- through its parser, so the server keeps it without knowing its shape.
    settings  JSONB    CHECK (settings IS NULL OR pg_column_size(settings) <= 4096),
    PRIMARY KEY (board_key, item_id),
    UNIQUE (board_key, position)
);

-- +goose Down
DROP TABLE board_items;
DROP TABLE boards;
