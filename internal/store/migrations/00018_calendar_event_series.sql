-- An occurrence of a repeating event knows the series it is one of: the
-- outside system's id for the repeating event itself. '' for an event that
-- happens once.

-- +goose Up
ALTER TABLE calendar_events
    ADD COLUMN series_ref TEXT NOT NULL DEFAULT '' CHECK (length(series_ref) <= 1100);
CREATE INDEX calendar_events_series_idx ON calendar_events (feed_id, series_ref) WHERE series_ref <> '';

-- +goose Down
DROP INDEX calendar_events_series_idx;
ALTER TABLE calendar_events DROP COLUMN series_ref;
