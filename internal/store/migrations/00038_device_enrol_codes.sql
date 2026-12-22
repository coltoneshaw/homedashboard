-- A single-use code that enrols one browser as a device. The link a parent
-- opens carries the code, never the device's own token. Only the code's hash
-- is kept, with when it lapses and when it was used.

-- +goose Up
CREATE TABLE device_enrol_codes (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    device_id  BIGINT      NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    code_hash  TEXT        NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX device_enrol_codes_device_idx ON device_enrol_codes (device_id);

-- +goose Down
DROP TABLE device_enrol_codes;
