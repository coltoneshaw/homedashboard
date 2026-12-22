-- A calendar a parent marks as health: every event of it goes to the wall as
-- "Appointment", with no place, notes, link or guests. The events are kept
-- whole; the words are left out when they are read for a screen.

-- +goose Up
ALTER TABLE calendar_feeds ADD COLUMN is_health BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE calendar_feeds DROP COLUMN is_health;
