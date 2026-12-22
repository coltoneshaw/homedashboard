-- Boards a parent made: a key, a name, who made it and when. The tiles on one
-- are kept in boards and board_items under the same key, and who sees it is a
-- visibility rule under "board.<key>"; neither is referenced here because a
-- board nobody has arranged has no boards row.

-- +goose Up
CREATE TABLE made_boards (
    id      BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    key     TEXT        NOT NULL UNIQUE CHECK (key ~ '^[a-z0-9][a-z0-9._-]{0,63}$'),
    name    TEXT        NOT NULL CHECK (name = btrim(name) AND char_length(name) BETWEEN 1 AND 40),
    made_by_id BIGINT   REFERENCES people (id) ON DELETE SET NULL,
    made_at TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE made_boards;
