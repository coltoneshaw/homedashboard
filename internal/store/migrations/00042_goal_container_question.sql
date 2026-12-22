-- A container can ask a question (the year's "what do we want this year to
-- be about?") and says who wrote its note and when.

-- +goose Up
ALTER TABLE goal_containers
  ADD COLUMN question TEXT NOT NULL DEFAULT '' CHECK (char_length(question) <= 200),
  ADD COLUMN note_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
  ADD COLUMN note_on DATE NULL;

-- +goose Down
ALTER TABLE goal_containers DROP COLUMN note_on, DROP COLUMN note_by_id, DROP COLUMN question;
