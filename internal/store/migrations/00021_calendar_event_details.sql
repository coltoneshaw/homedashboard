-- More of what a calendar says about an event: where it is, its notes, its
-- page in the calendar, and who is invited with what each answered.

-- +goose Up
ALTER TABLE calendar_events
    ADD COLUMN location TEXT  NOT NULL DEFAULT '' CHECK (length(location) <= 500),
    ADD COLUMN notes    TEXT  NOT NULL DEFAULT '' CHECK (length(notes) <= 4000),
    ADD COLUMN link     TEXT  NOT NULL DEFAULT '' CHECK (length(link) <= 600),
    ADD COLUMN guests   JSONB NOT NULL DEFAULT '[]'
        CHECK (jsonb_typeof(guests) = 'array' AND pg_column_size(guests) <= 16384);

-- +goose Down
ALTER TABLE calendar_events
    DROP COLUMN location,
    DROP COLUMN notes,
    DROP COLUMN link,
    DROP COLUMN guests;
