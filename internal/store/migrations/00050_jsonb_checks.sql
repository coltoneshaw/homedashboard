-- +goose Up
-- docs/sql.md section 2: every JSONB column has a size CHECK and, where it
-- must be an object, a jsonb_typeof CHECK. Every row written so far is an
-- object well under these limits.
ALTER TABLE board_items ADD CONSTRAINT board_items_schedule_check
    CHECK (schedule IS NULL OR (jsonb_typeof(schedule) = 'object' AND pg_column_size(schedule) <= 1024));
ALTER TABLE boards ADD CONSTRAINT boards_schedule_check
    CHECK (schedule IS NULL OR (jsonb_typeof(schedule) = 'object' AND pg_column_size(schedule) <= 1024));
ALTER TABLE worker_state ADD CONSTRAINT worker_state_data_check
    CHECK (jsonb_typeof(data) = 'object' AND pg_column_size(data) <= 16384);

-- +goose Down
ALTER TABLE worker_state DROP CONSTRAINT worker_state_data_check;
ALTER TABLE boards DROP CONSTRAINT boards_schedule_check;
ALTER TABLE board_items DROP CONSTRAINT board_items_schedule_check;
