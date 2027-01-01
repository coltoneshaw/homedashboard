-- A template keeps up to 6 lists, in order, like a project. The first is
-- its tasks list (is_tasks), which has no name of its own (it takes the
-- project's) and no price. Each template row is on one of its template's
-- lists. Every template's rows move onto a tasks list made for it.
--
-- The built-in trip gets a second list, Packing: its three Pack rows move
-- there and Toothbrushes joins them, but only when its rows are still the
-- ones that shipped. A trip a household changed is left alone.

-- +goose Up
CREATE TABLE project_template_lists (
    id          BIGINT  GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    template_id BIGINT  NOT NULL REFERENCES project_templates (id) ON DELETE CASCADE,
    sort_order  INT     NOT NULL CHECK (sort_order BETWEEN 0 AND 5),
    is_tasks    BOOLEAN NOT NULL,
    name        TEXT    NULL CHECK (name = btrim(name) AND char_length(name) BETWEEN 1 AND 60),
    uses_price  BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (template_id, id),
    CONSTRAINT project_template_lists_order_key UNIQUE (template_id, sort_order) DEFERRABLE INITIALLY DEFERRED,
    CHECK (is_tasks = (sort_order = 0)),
    CHECK (is_tasks = (name IS NULL)),
    CHECK (NOT (is_tasks AND uses_price))
);
CREATE UNIQUE INDEX project_template_lists_one_tasks_idx ON project_template_lists (template_id) WHERE is_tasks;

INSERT INTO project_template_lists (template_id, sort_order, is_tasks)
SELECT id, 0, TRUE FROM project_templates;

ALTER TABLE project_template_rows ADD COLUMN list_id BIGINT NULL;
UPDATE project_template_rows r SET list_id = l.id
FROM project_template_lists l WHERE l.template_id = r.template_id AND l.is_tasks;
ALTER TABLE project_template_rows ALTER COLUMN list_id SET NOT NULL;
ALTER TABLE project_template_rows ADD CONSTRAINT project_template_rows_list_fkey
    FOREIGN KEY (template_id, list_id) REFERENCES project_template_lists (template_id, id) ON DELETE CASCADE;
CREATE INDEX project_template_rows_list_idx ON project_template_rows (list_id, sort_order);

WITH trip AS (
    SELECT t.id FROM project_templates t
    WHERE t.key = 'trip'
      AND (SELECT array_agg(r.title ORDER BY r.sort_order, r.id) FROM project_template_rows r WHERE r.template_id = t.id)
          = ARRAY['Book where to stay', 'Check the car', 'Pack clothes', 'Pack chargers', 'Pack snacks']
), packing AS (
    INSERT INTO project_template_lists (template_id, sort_order, is_tasks, name)
    SELECT id, 1, FALSE, 'Packing' FROM trip
    RETURNING id, template_id
), moved AS (
    UPDATE project_template_rows r
    SET list_id = p.id,
        title = CASE r.title WHEN 'Pack clothes' THEN 'Clothes' WHEN 'Pack chargers' THEN 'Chargers' ELSE 'Snacks' END,
        sort_order = CASE r.title WHEN 'Pack clothes' THEN 0 WHEN 'Pack chargers' THEN 1 ELSE 2 END,
        who = 'anyone'
    FROM packing p
    WHERE r.template_id = p.template_id AND r.title IN ('Pack clothes', 'Pack chargers', 'Pack snacks')
    RETURNING r.id
)
INSERT INTO project_template_rows (template_id, list_id, title, days_before, sort_order, who)
SELECT template_id, id, 'Toothbrushes', 0, 3, 'anyone' FROM packing;

-- +goose Down
WITH packing AS (
    SELECT l.id, l.template_id FROM project_template_lists l
    JOIN project_templates t ON t.id = l.template_id
    WHERE t.key = 'trip' AND l.name = 'Packing'
      AND (SELECT array_agg(r.title ORDER BY r.sort_order, r.id) FROM project_template_rows r WHERE r.list_id = l.id)
          = ARRAY['Clothes', 'Chargers', 'Snacks', 'Toothbrushes']
)
UPDATE project_template_rows r
SET list_id = tasks.id,
    title = 'Pack ' || lower(r.title),
    sort_order = CASE r.title WHEN 'Clothes' THEN 2 WHEN 'Chargers' THEN 3 ELSE 4 END
FROM packing p
JOIN project_template_lists tasks ON tasks.template_id = p.template_id AND tasks.is_tasks
WHERE r.list_id = p.id AND r.title IN ('Clothes', 'Chargers', 'Snacks');

DELETE FROM project_template_rows r
USING project_template_lists l WHERE l.id = r.list_id AND NOT l.is_tasks;
ALTER TABLE project_template_rows DROP CONSTRAINT project_template_rows_list_fkey;
DROP INDEX project_template_rows_list_idx;
ALTER TABLE project_template_rows DROP COLUMN list_id;
DROP TABLE project_template_lists;
