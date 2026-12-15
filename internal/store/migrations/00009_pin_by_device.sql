-- A PIN now says who is there by itself: nobody picks a face first. So a
-- wrong PIN is no longer a wrong guess at one person's, and the count of
-- them is kept for the screen it was tapped on.

-- +goose Up
DROP TABLE pin_throttle;
CREATE TABLE pin_throttle (
    device_id    BIGINT      PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    failures     INT         NOT NULL DEFAULT 0 CHECK (failures >= 0),
    locked_until TIMESTAMPTZ NULL,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE pin_throttle;
CREATE TABLE pin_throttle (
    person_id    BIGINT      NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    device_id    BIGINT      NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    failures     INT         NOT NULL DEFAULT 0 CHECK (failures >= 0),
    locked_until TIMESTAMPTZ NULL,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (person_id, device_id)
);
