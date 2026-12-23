-- +goose Up
-- bare_device_id is the screen a buy was made on when nobody was signed in
-- there. Only that screen may take it back within five minutes. Rows from
-- before read as not bought at a bare wall. A removed screen clears it.
ALTER TABLE reward_redemptions
    ADD COLUMN bare_device_id BIGINT NULL REFERENCES devices (id) ON DELETE SET NULL,
    ADD CONSTRAINT reward_redemptions_bare_buy CHECK (bare_device_id IS NULL OR kind = 'buy');

-- +goose Down
ALTER TABLE reward_redemptions
    DROP CONSTRAINT reward_redemptions_bare_buy,
    DROP COLUMN bare_device_id;
