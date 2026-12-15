-- The calendars the wall is fed from, and their events for the window that
-- is kept (a year back, two ahead).
--
-- A feed is one calendar as an outside system (Google) has it. It is read
-- through one parent's connection; when two parents can both see a shared
-- calendar it is still one feed, and when the parent it was read through
-- disconnects, the other's next sync takes it over with its settings.
-- can_write and etag are kept for the day the dashboard writes back.

-- +goose Up
CREATE TABLE calendar_feeds (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- The outside system's own id for the calendar. Often an email address,
    -- so it never goes to a screen.
    outside_ref TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 300),
    account_id  BIGINT      NULL REFERENCES integration_accounts (id) ON DELETE SET NULL,
    name        TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    -- Whose it is on the wall. NULL is everyone's.
    person_id   BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    shows       TEXT        NOT NULL CHECK (shows IN ('everything', 'busy', 'hidden')),
    can_write   BOOLEAN     NOT NULL,
    -- When its events were last read at all, and last read whole.
    pulled_at   TIMESTAMPTZ,
    filled_at   TIMESTAMPTZ,
    sort_order  INT         NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX calendar_feeds_ref_key ON calendar_feeds (outside_ref);
CREATE INDEX calendar_feeds_account_idx ON calendar_feeds (account_id);

CREATE TABLE calendar_events (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    feed_id     BIGINT      NOT NULL REFERENCES calendar_feeds (id) ON DELETE CASCADE,
    outside_ref TEXT        NOT NULL CHECK (length(outside_ref) BETWEEN 1 AND 1100),
    etag        TEXT        NOT NULL CHECK (length(etag) <= 200),
    title       TEXT        NOT NULL CHECK (length(title) <= 300),
    starts_at   TIMESTAMPTZ NOT NULL,
    ends_at     TIMESTAMPTZ NOT NULL,
    -- An all-day event runs from midnight to midnight where the household
    -- lives.
    all_day     BOOLEAN     NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    CHECK (ends_at >= starts_at)
);
CREATE UNIQUE INDEX calendar_events_ref_key ON calendar_events (feed_id, outside_ref);
CREATE INDEX calendar_events_span_idx ON calendar_events (starts_at, ends_at);

-- +goose Down
DROP TABLE calendar_events;
DROP TABLE calendar_feeds;
