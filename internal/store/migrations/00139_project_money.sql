-- +goose Up
-- A project's link to one budget category, by the budget app's own id for
-- it. No foreign key into Money: its rows are per month and a sync can drop
-- a category, so Money is asked whether the id is still there. Never an
-- amount or a name.
CREATE TABLE project_money (
    project_id   BIGINT PRIMARY KEY REFERENCES projects (id) ON DELETE CASCADE,
    category_ref TEXT NOT NULL CHECK (length(category_ref) BETWEEN 1 AND 100),
    added_at     TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE project_money;
