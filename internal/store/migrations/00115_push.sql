-- +goose Up
-- Notices on a phone. One row per device: the person who turned them on there
-- and where their pushes go. The address and the keys are sealed with
-- INTEGRATIONS_SEAL_KEY and bound to the device. endpoint_hash is a keyed hash,
-- so the same address cannot be taken twice and the row still says nothing.
CREATE TABLE push_subscriptions (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    device_id       BIGINT      NOT NULL CONSTRAINT push_subscriptions_device_key UNIQUE REFERENCES devices (id) ON DELETE CASCADE,
    person_id       BIGINT      NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    endpoint_sealed TEXT        NOT NULL CONSTRAINT push_subscriptions_endpoint_check CHECK (endpoint_sealed <> ''),
    keys_sealed     TEXT        NOT NULL CONSTRAINT push_subscriptions_keys_check CHECK (keys_sealed <> ''),
    endpoint_hash   TEXT        NOT NULL CONSTRAINT push_subscriptions_endpoint_key UNIQUE CONSTRAINT push_subscriptions_hash_check CHECK (endpoint_hash <> ''),
    -- Whose service carries the push. Never the host or the path.
    service         TEXT        NOT NULL CONSTRAINT push_subscriptions_service_check CHECK (service IN ('apple', 'google', 'mozilla')),
    -- Which VAPID key it was made with. A new key needs a new subscription.
    vapid_id        TEXT        NOT NULL CONSTRAINT push_subscriptions_vapid_check CHECK (vapid_id ~ '^[0-9a-f]{16}$'),
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL,
    last_sent_at    TIMESTAMPTZ NULL,
    -- Failures in a row, and when the first of them was. A push that arrives
    -- clears both.
    failures        INT         NOT NULL DEFAULT 0,
    first_failed_at TIMESTAMPTZ NULL,
    CONSTRAINT push_subscriptions_failures_check CHECK (failures >= 0 AND (failures > 0) = (first_failed_at IS NOT NULL))
);
CREATE INDEX push_subscriptions_person_idx ON push_subscriptions (person_id);

-- One notice on its way to one phone. The push holds only a random token; its
-- hash is here from just before the push leaves, so the phone can ask for its
-- line as soon as the push arrives.
CREATE TABLE push_deliveries (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    subscription_id BIGINT      NOT NULL REFERENCES push_subscriptions (id) ON DELETE CASCADE,
    notice_id       BIGINT      NOT NULL REFERENCES notices (id) ON DELETE CASCADE,
    state           TEXT        NOT NULL DEFAULT 'waiting' CONSTRAINT push_deliveries_state_check CHECK (state IN ('waiting', 'sent', 'dropped', 'failed')),
    token_hash      TEXT        NULL CONSTRAINT push_deliveries_token_key UNIQUE,
    token_at        TIMESTAMPTZ NULL,
    attempts        INT         NOT NULL DEFAULT 0 CONSTRAINT push_deliveries_attempts_check CHECK (attempts >= 0),
    next_try_at     TIMESTAMPTZ NOT NULL,
    claimed_until   TIMESTAMPTZ NULL,
    sent_at         TIMESTAMPTZ NULL,
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL,
    CONSTRAINT push_deliveries_subscription_notice_key UNIQUE (subscription_id, notice_id),
    CONSTRAINT push_deliveries_token_check CHECK ((token_hash IS NULL) = (token_at IS NULL)),
    CONSTRAINT push_deliveries_sent_check CHECK ((state = 'sent') = (sent_at IS NOT NULL))
);
CREATE INDEX push_deliveries_notice_idx ON push_deliveries (notice_id);
CREATE INDEX push_deliveries_waiting_idx ON push_deliveries (next_try_at) WHERE state = 'waiting';

-- How far the job has read the notices. One row, which the job makes.
-- notices_read_to is the number of the last one, not a foreign key: a notice is
-- deleted when it comes down.
CREATE TABLE push_state (
    id              SMALLINT    PRIMARY KEY CHECK (id = 1),
    notices_read_to BIGINT      NOT NULL CONSTRAINT push_state_read_check CHECK (notices_read_to >= 0),
    updated_at      TIMESTAMPTZ NOT NULL
);

-- The hours no phone is sent anything but an urgent notice, on the
-- household's clock. Both empty is no such hours.
ALTER TABLE household_settings
    ADD COLUMN push_quiet_from TIME NULL DEFAULT '22:00',
    ADD COLUMN push_quiet_to   TIME NULL DEFAULT '06:00',
    ADD CONSTRAINT household_settings_push_quiet_check CHECK ((push_quiet_from IS NULL) = (push_quiet_to IS NULL));

-- +goose Down
ALTER TABLE household_settings
    DROP CONSTRAINT household_settings_push_quiet_check,
    DROP COLUMN push_quiet_to,
    DROP COLUMN push_quiet_from;
DROP TABLE push_state;
DROP TABLE push_deliveries;
DROP TABLE push_subscriptions;
