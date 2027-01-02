-- +goose Up
-- Keep in touch: how often the parents mean to call or see a contact, and
-- the calls and visits they log. Both are for the parents alone, as the
-- private part is, and read only by the contacts module's touch queries.
ALTER TABLE contacts
    ADD COLUMN every_weeks SMALLINT NULL CHECK (every_weeks BETWEEN 1 AND 52);

CREATE TABLE contact_touches (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    contact_id BIGINT NOT NULL REFERENCES contacts(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('call', 'visit')),
    day DATE NOT NULL CHECK (day >= DATE '2000-01-01'),
    -- by_id is the parent who logged it; empty once they are removed.
    by_id BIGINT NULL REFERENCES people(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX contact_touches_contact_idx ON contact_touches (contact_id, day DESC, id DESC);
CREATE INDEX contact_touches_by_idx ON contact_touches (by_id);

-- +goose Down
DROP TABLE contact_touches;
ALTER TABLE contacts DROP COLUMN every_weeks;
