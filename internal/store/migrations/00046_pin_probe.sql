-- Setting a PIN answers "someone else has that PIN", which tells the asker
-- which PINs are taken. Each such answer is counted against the asker, with
-- the same five-then-lock rule as a wrong PIN on a screen. The asker is a
-- device, a person or a token, so the key is text.

-- +goose Up
CREATE TABLE pin_probe (
    asker        TEXT        PRIMARY KEY,
    failures     INT         NOT NULL DEFAULT 0 CHECK (failures >= 0),
    locked_until TIMESTAMPTZ NULL,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE pin_probe;
