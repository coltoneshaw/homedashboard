-- The sample table behind /api/v1/notes. Replace it with your first real
-- table; keep the shape: a CHECK on every column the application assumes, and
-- a Down that actually runs.

-- +goose Up
CREATE TABLE notes (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    body       TEXT        NOT NULL CHECK (length(body) BETWEEN 1 AND 2000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE notes;
