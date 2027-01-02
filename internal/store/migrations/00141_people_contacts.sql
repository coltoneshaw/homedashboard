-- +goose Up
-- People: someone outside the house the family keeps dates for. A contact is
-- never a person of the household: it is never in a picker, never given a
-- task. who is one stored line, such as "Jo's mother". A contact a parent
-- marks is_parents_only is read by the parents alone, with its dates.
CREATE TABLE contacts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 80 AND name = btrim(name)),
    who TEXT NULL CHECK (char_length(btrim(who)) BETWEEN 1 AND 80 AND who = btrim(who)),
    is_parents_only BOOLEAN NOT NULL DEFAULT FALSE,
    added_by_id BIGINT NULL REFERENCES people(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX contacts_added_by_idx ON contacts (added_by_id);

-- A contact's dates: a birthday, an anniversary or another day with a label,
-- each a month and a day that come round every year, and the year when it is
-- known. February 29 is a date; with a year, the year is a leap year.
CREATE TABLE contact_dates (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    contact_id BIGINT NOT NULL REFERENCES contacts(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('birthday', 'anniversary', 'other')),
    label TEXT NULL CHECK (char_length(btrim(label)) BETWEEN 1 AND 40 AND label = btrim(label)),
    month INTEGER NOT NULL CHECK (month BETWEEN 1 AND 12),
    day INTEGER NOT NULL,
    year INTEGER NULL CHECK (year BETWEEN 1900 AND 2200),
    created_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT contact_dates_kind_label_check CHECK ((kind = 'other') = (label IS NOT NULL)),
    CONSTRAINT contact_dates_day_check CHECK (
        day BETWEEN 1 AND CASE WHEN month = 2 THEN 29 WHEN month IN (4, 6, 9, 11) THEN 30 ELSE 31 END
    ),
    CONSTRAINT contact_dates_leap_check CHECK (
        NOT (month = 2 AND day = 29) OR year IS NULL OR (year % 4 = 0 AND (year % 100 <> 0 OR year % 400 = 0))
    )
);
CREATE INDEX contact_dates_contact_idx ON contact_dates (contact_id);

-- +goose Down
DROP TABLE contact_dates;
DROP TABLE contacts;
