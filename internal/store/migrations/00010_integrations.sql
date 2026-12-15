-- Outside systems the dashboard is connected to: what a parent has set for
-- each (an address, which calendars) and how the last attempt to reach it
-- went. Secrets are not here and never will be: tokens come from the
-- environment. An integration with no row has nothing set and has never
-- been tried, so one added to the code later needs no migration.

-- +goose Up
CREATE TABLE integrations (
    integration_key TEXT        PRIMARY KEY CHECK (integration_key ~ '^[a-z][a-z0-9_]{0,39}$'),
    settings        JSONB       NOT NULL CHECK (jsonb_typeof(settings) = 'object' AND pg_column_size(settings) <= 16384),
    -- When it was last tried, when it last answered, and why the last try
    -- failed in a sentence fit for Admin ('' when it did not).
    checked_at      TIMESTAMPTZ,
    ok_at           TIMESTAMPTZ,
    failure         TEXT        NOT NULL CHECK (length(failure) <= 300),
    updated_at      TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE integrations;
