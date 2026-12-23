-- A wrong PIN was a counter on the device that any right PIN set back to
-- zero, so a kid who knew their own PIN could guess at a parent's forever.
-- Each wrong PIN is now a row of its own, and the device takes a PIN only
-- while the last 15 minutes and the last 24 hours have room. Only time, a
-- parent's right PIN (the 15 minutes only), a parent's unlock or a PIN being
-- set takes a row away.

-- +goose Up
CREATE TABLE pin_misses (
    id        BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    device_id BIGINT      NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    missed_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX pin_misses_device_at_idx ON pin_misses (device_id, missed_at);

ALTER TABLE pin_throttle DROP COLUMN failures;
ALTER TABLE pin_throttle DROP COLUMN locked_until;
-- cleared_through: the last miss when a parent's PIN was last right; misses
-- up to it no longer count toward the 15 minutes. A miss's id, not a time,
-- so a miss in the same instant is still after it. day_told_at: when the
-- parents were last told this device filled its 24 hours, so they are told
-- once a window.
ALTER TABLE pin_throttle ADD COLUMN cleared_through BIGINT NULL CHECK (cleared_through > 0);
ALTER TABLE pin_throttle ADD COLUMN day_told_at TIMESTAMPTZ NULL;

-- +goose Down
ALTER TABLE pin_throttle DROP COLUMN day_told_at;
ALTER TABLE pin_throttle DROP COLUMN cleared_through;
ALTER TABLE pin_throttle ADD COLUMN failures INT NOT NULL DEFAULT 0 CHECK (failures >= 0);
ALTER TABLE pin_throttle ADD COLUMN locked_until TIMESTAMPTZ NULL;
DROP TABLE pin_misses;
