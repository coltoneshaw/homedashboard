-- PLACEHOLDER NUMBER: 00134 follows step 1's 00133; the lead gives the real
-- number before the pull request opens.
--
-- A project keeps up to 6 lists in use. The first is its tasks list
-- (is_tasks), which stays while the project is going. A parent may put any
-- other away (put_away_at) and bring it back. Each project's one list moves
-- in as its tasks list.

-- +goose Up
CREATE TABLE project_lists (
    project_id BIGINT  NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    list_id    BIGINT  NOT NULL UNIQUE REFERENCES lists (id),
    sort_order INTEGER NOT NULL CHECK (sort_order >= 0),
    is_tasks   BOOLEAN NOT NULL,
    put_away_at TIMESTAMPTZ NULL,
    PRIMARY KEY (project_id, list_id),
    UNIQUE (project_id, sort_order),
    CHECK (is_tasks = (sort_order = 0)),
    CHECK (NOT is_tasks OR put_away_at IS NULL)
);
CREATE UNIQUE INDEX project_lists_one_tasks_idx ON project_lists (project_id) WHERE is_tasks;

INSERT INTO project_lists (project_id, list_id, sort_order, is_tasks)
SELECT id, list_id, 0, TRUE FROM projects;

ALTER TABLE projects DROP COLUMN list_id;

-- +goose Down
ALTER TABLE projects ADD COLUMN list_id BIGINT NULL UNIQUE REFERENCES lists (id);
UPDATE projects p SET list_id = pl.list_id
FROM project_lists pl WHERE pl.project_id = p.id AND pl.is_tasks;
ALTER TABLE projects ALTER COLUMN list_id SET NOT NULL;
DROP TABLE project_lists;
