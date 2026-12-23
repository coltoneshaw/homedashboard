-- A waiting screen asks about its claim every few seconds. polled_at is when
-- it last did, so a code whose browser went away stops holding a slot.

-- +goose Up
ALTER TABLE device_claims ADD COLUMN polled_at TIMESTAMPTZ;
UPDATE device_claims SET polled_at = created_at;
ALTER TABLE device_claims ALTER COLUMN polled_at SET NOT NULL;

-- +goose Down
ALTER TABLE device_claims DROP COLUMN polled_at;
