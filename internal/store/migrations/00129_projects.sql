-- Projects: a named thing with a day that holds together a board the module
-- made (made_boards.key) and a platform list (lists.id). A template is the
-- rows a new project's list starts with, each due some days before the day.
-- A built-in template has a key the screen keys its starting layout on; a
-- parent's saved one has none. Nothing here is deleted by a route: a project
-- is over or going.

-- +goose Up
CREATE TABLE project_templates (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    key         TEXT        NULL CHECK (key ~ '^[a-z][a-z0-9-]{0,29}$'),
    name        TEXT        NOT NULL CHECK (name = btrim(name) AND char_length(name) BETWEEN 1 AND 60),
    blurb       TEXT        NOT NULL DEFAULT '' CHECK (char_length(blurb) <= 120),
    day_means   TEXT        NOT NULL CHECK (day_means IN ('on', 'by')),
    has_dinner  BOOLEAN     NOT NULL DEFAULT false,
    is_saved    BOOLEAN     NOT NULL DEFAULT false,
    made_by_id  BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    archived_at TIMESTAMPTZ NULL,
    CHECK (key IS NULL OR NOT is_saved)
);
CREATE UNIQUE INDEX project_templates_key ON project_templates (key) WHERE key IS NOT NULL;

CREATE TABLE project_template_rows (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    template_id BIGINT NOT NULL REFERENCES project_templates (id) ON DELETE CASCADE,
    title       TEXT   NOT NULL CHECK (title = btrim(title) AND char_length(title) BETWEEN 1 AND 120),
    note        TEXT   NOT NULL DEFAULT '' CHECK (char_length(note) <= 200),
    days_before INT    NOT NULL CHECK (days_before BETWEEN 0 AND 365),
    sort_order  INT    NOT NULL DEFAULT 0
);
CREATE INDEX project_template_rows_template_idx ON project_template_rows (template_id, sort_order);

CREATE TABLE projects (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name            TEXT        NOT NULL CHECK (name = btrim(name) AND char_length(name) BETWEEN 1 AND 60),
    day             DATE        NOT NULL,
    start_time      TIME        NULL,
    end_time        TIME        NULL,
    template_id     BIGINT      NULL REFERENCES project_templates (id) ON DELETE SET NULL,
    board_key       TEXT        NOT NULL UNIQUE REFERENCES made_boards (key),
    list_id         BIGINT      NOT NULL UNIQUE REFERENCES lists (id),
    state           TEXT        NOT NULL DEFAULT 'going' CHECK (state IN ('going', 'over')),
    is_for_everyone BOOLEAN     NOT NULL,
    made_by_id      BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL,
    over_at         TIMESTAMPTZ NULL,
    CHECK ((start_time IS NULL) = (end_time IS NULL)),
    CHECK (end_time IS NULL OR end_time > start_time),
    CHECK ((state = 'over') = (over_at IS NOT NULL))
);
CREATE INDEX projects_state_idx ON projects (state, day);

CREATE TABLE project_people (
    project_id BIGINT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    person_id  BIGINT NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, person_id)
);
CREATE INDEX project_people_person_idx ON project_people (person_id);

-- +goose Down
DROP TABLE project_people;
DROP TABLE projects;
DROP TABLE project_template_rows;
DROP TABLE project_templates;
