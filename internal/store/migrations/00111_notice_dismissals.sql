-- +goose Up
-- A person who dismisses a notice has seen it: the source raising it again
-- does not put it back. The dismissal stands until the source clears it
-- (dismissal_ended_at) or the dismissed notice would have expired.
ALTER TABLE notices ADD COLUMN dismissed_at TIMESTAMPTZ;
ALTER TABLE notices ADD COLUMN dismissal_ended_at TIMESTAMPTZ;
ALTER TABLE notices ADD CONSTRAINT notices_dismissed_check
    CHECK (dismissed_at IS NULL OR cleared_at IS NOT NULL);
ALTER TABLE notices ADD CONSTRAINT notices_dismissal_ended_check
    CHECK (dismissal_ended_at IS NULL OR dismissed_at IS NOT NULL);
CREATE INDEX notices_dismissed_idx ON notices (type, subject, COALESCE(person_id, 0), audience, people_key)
    WHERE dismissed_at IS NOT NULL AND dismissal_ended_at IS NULL;

-- +goose Down
DROP INDEX notices_dismissed_idx;
ALTER TABLE notices DROP CONSTRAINT notices_dismissal_ended_check;
ALTER TABLE notices DROP CONSTRAINT notices_dismissed_check;
ALTER TABLE notices DROP COLUMN dismissal_ended_at;
ALTER TABLE notices DROP COLUMN dismissed_at;
