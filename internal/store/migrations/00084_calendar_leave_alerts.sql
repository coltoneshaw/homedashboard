-- +goose Up
-- Calendar: the time-to-leave alerts already raised, so each one is raised
-- once for an event and its start. A row is named by the notice's subject,
-- which holds the event's id and its start: an event that moves is a new
-- subject, and alerts again. Dismissing the notice leaves the row, so it does
-- not come back for that start; when the job takes a notice down itself, the
-- row goes, so it can be raised again before the start. said_hash is what the notice says and to
-- whom, so a notice still up is changed when the event's words or readers
-- change. The event's id is in the subject and not a foreign key: a row must
-- outlive its event, because the run after an event is removed is what takes
-- its notice down. Rows go a day after their start.
CREATE TABLE calendar_leave_alerts (
    subject   TEXT        PRIMARY KEY CHECK (subject ~ '^event-[0-9]+-[0-9]+$' AND length(subject) <= 120),
    said_hash TEXT        NOT NULL CHECK (said_hash ~ '^[0-9a-f]{64}$'),
    starts_at TIMESTAMPTZ NOT NULL,
    raised_at TIMESTAMPTZ NOT NULL,
    CHECK (raised_at < starts_at)
);

-- +goose Down
DROP TABLE calendar_leave_alerts;
