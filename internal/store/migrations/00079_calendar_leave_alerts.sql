-- +goose Up
-- Calendar: the time-to-leave alerts already raised, so each one is raised
-- once. A row is named by the notice's subject, which holds the event and its
-- start: an event that moves is a new subject, and alerts again. Dismissing
-- the notice leaves the row, so the alert does not come back. Rows go a day
-- after their start. said_hash is what the notice said and to whom: when that
-- changes before the start (a calendar marked health, or shown to fewer
-- people), the notice is taken down and raised again as it now is.
CREATE TABLE calendar_leave_alerts (
    subject   TEXT        PRIMARY KEY CHECK (subject ~ '^event-[0-9]+-[0-9]+$' AND length(subject) <= 120),
    said_hash TEXT        NOT NULL CHECK (said_hash ~ '^[0-9a-f]{64}$'),
    starts_at TIMESTAMPTZ NOT NULL,
    raised_at TIMESTAMPTZ NOT NULL,
    CHECK (raised_at < starts_at)
);

-- +goose Down
DROP TABLE calendar_leave_alerts;
