-- A template row says who it is handed to when a project is made: anyone
-- among the helpers, or a parent. A template carries a few short note lines
-- the screen puts on a note tile: at most 6, each 1 to 80 characters. The
-- built-in templates already kept get their values here; a new household
-- gets them from the module's own list.

-- +goose Up
ALTER TABLE project_template_rows
    ADD COLUMN who TEXT NOT NULL DEFAULT 'anyone' CHECK (who IN ('anyone', 'parent'));

ALTER TABLE project_templates
    ADD COLUMN notes TEXT[] NOT NULL DEFAULT '{}' CHECK (
        cardinality(notes) <= 6
        AND (cardinality(notes) = 0 OR (array_ndims(notes) = 1 AND array_lower(notes, 1) = 1))
        AND array_position(notes, NULL) IS NULL
        AND NOT ('' = ANY (notes))
        AND char_length(coalesce(notes[1], '')) <= 80
        AND char_length(coalesce(notes[2], '')) <= 80
        AND char_length(coalesce(notes[3], '')) <= 80
        AND char_length(coalesce(notes[4], '')) <= 80
        AND char_length(coalesce(notes[5], '')) <= 80
        AND char_length(coalesce(notes[6], '')) <= 80
    );

UPDATE project_template_rows r SET who = 'parent'
FROM project_templates t
WHERE t.id = r.template_id AND (t.key, r.title) IN (
    ('hosting', 'Pick a menu'), ('hosting', 'Ask about allergies'), ('hosting', 'Shop for food'),
    ('moving', 'Get boxes'), ('moving', 'Move the furniture'),
    ('trip', 'Book where to stay'), ('trip', 'Check the car'));

UPDATE project_templates SET notes = ARRAY['Ask about food allergies', 'Spare blankets', 'Bedtime'] WHERE key = 'hosting';
UPDATE project_templates SET notes = ARRAY['Label every box', 'Keep the tools out'] WHERE key = 'moving';
UPDATE project_templates SET notes = ARRAY['Check the weather', 'Leave a key with someone'] WHERE key = 'trip';

-- +goose Down
ALTER TABLE project_templates DROP COLUMN notes;
ALTER TABLE project_template_rows DROP COLUMN who;
