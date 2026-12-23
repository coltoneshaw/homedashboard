-- +goose Up
-- Tasks: a plain to-do a person, or a parent for them, adds. One person each.
-- A removed person takes their tasks with them; the person who made or ticked
-- one stays only as a name that may go.
CREATE TABLE tasks (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title         TEXT        NOT NULL CHECK (char_length(title) BETWEEN 1 AND 120),
    note          TEXT        NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    person_id     BIGINT      NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    due_on        DATE        NULL,
    created_by_id BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    done_on       DATE        NULL,
    done_by_id    BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL,
    CONSTRAINT tasks_done_by_check CHECK (done_by_id IS NULL OR done_on IS NOT NULL)
);
CREATE INDEX tasks_person_idx ON tasks (person_id, done_on);

-- +goose Down
DROP TABLE tasks;
