-- +goose Up
-- The household's order of what the dock's plus button offers, and which are
-- hidden. An id is one a module's screen registers; the server knows none.
CREATE TABLE plus_actions (
    action_id TEXT PRIMARY KEY CHECK (char_length(action_id) <= 64 AND action_id ~ '^[a-z][a-z0-9]{0,29}\.[a-z][a-zA-Z0-9]{0,39}$'),
    position INTEGER NOT NULL UNIQUE CHECK (position >= 0 AND position < 64),
    is_on    BOOLEAN NOT NULL
);

-- +goose Down
DROP TABLE plus_actions;
