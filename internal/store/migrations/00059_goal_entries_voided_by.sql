-- +goose Up
-- Who took an entry back. Null on an entry not voided, on one voided before
-- this column, by a token or the bare wall, or by a person since deleted.
ALTER TABLE goal_entries ADD COLUMN voided_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL;
ALTER TABLE goal_entries ADD CONSTRAINT goal_entries_voided_by_check
  CHECK (voided_by_id IS NULL OR voided_at IS NOT NULL);

-- +goose Down
ALTER TABLE goal_entries DROP CONSTRAINT goal_entries_voided_by_check;
ALTER TABLE goal_entries DROP COLUMN voided_by_id;
