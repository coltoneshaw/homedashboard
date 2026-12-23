-- +goose Up
-- done_by_id is the parent who made a choice for someone else at that
-- person's page. person_id stays who it is for. Empty when the person chose
-- for themselves, and for rows from before. A removed person clears it.
ALTER TABLE reward_redemptions
    ADD COLUMN done_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
    ADD CONSTRAINT reward_redemptions_done_by CHECK (done_by_id IS NULL OR person_id IS NOT NULL AND done_by_id <> person_id);

-- +goose Down
ALTER TABLE reward_redemptions
    DROP CONSTRAINT reward_redemptions_done_by,
    DROP COLUMN done_by_id;
