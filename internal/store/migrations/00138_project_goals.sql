-- +goose Up
-- A project links to goals, by series, so a link carries on when a goal
-- repeats. Projects never reads Goals' tables: it asks Goals which of its
-- links the reader may see (home.GoalSeer). The foreign key to goal_series
-- is only there so removing a goal removes its links. A project keeps at
-- most 6, which the handler holds.
CREATE TABLE project_goals (
    project_id BIGINT      NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    series_id  BIGINT      NOT NULL REFERENCES goal_series (id) ON DELETE CASCADE,
    added_at   TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (project_id, series_id)
);

CREATE INDEX project_goals_series_idx ON project_goals (series_id);

-- +goose Down
DROP TABLE project_goals;
