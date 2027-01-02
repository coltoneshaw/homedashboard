-- +goose Up
-- People, step 2. A contact gains a group, the household person they are
-- related to and as whose (as_their, such as "mother"), what they like and
-- what they cannot eat. These show to everyone who may see the contact.
ALTER TABLE contacts
    ADD COLUMN contact_group TEXT NULL
        CHECK (contact_group IN ('family', 'friend', 'neighbor', 'school', 'work', 'other')),
    ADD COLUMN related_to_id BIGINT NULL REFERENCES people(id) ON DELETE SET NULL,
    ADD COLUMN as_their TEXT NULL
        CHECK (char_length(btrim(as_their)) BETWEEN 1 AND 40 AND as_their = btrim(as_their)),
    ADD COLUMN likes TEXT NULL
        CHECK (char_length(btrim(likes)) BETWEEN 1 AND 200 AND likes = btrim(likes)),
    ADD COLUMN allergies TEXT NULL
        CHECK (char_length(btrim(allergies)) BETWEEN 1 AND 200 AND allergies = btrim(allergies));
CREATE INDEX contacts_related_to_idx ON contacts (related_to_id);

-- A contact's private part, for the parents alone: kept in its own table so
-- no ordinary read of contacts can select it by accident. One row at most
-- per contact; a part with nothing in it has no row.
CREATE TABLE contact_details (
    contact_id BIGINT PRIMARY KEY REFERENCES contacts(id) ON DELETE CASCADE,
    phone TEXT NULL CHECK (char_length(btrim(phone)) BETWEEN 1 AND 40 AND phone = btrim(phone)),
    email TEXT NULL CHECK (
        char_length(email) BETWEEN 3 AND 200 AND email ~ '^[^@[:space:]]+@[^@[:space:]]+\.[^@[:space:]]+$'
    ),
    address TEXT NULL CHECK (char_length(btrim(address)) BETWEEN 1 AND 300 AND address = btrim(address)),
    notes TEXT NULL CHECK (char_length(btrim(notes)) BETWEEN 1 AND 2000 AND notes = btrim(notes)),
    updated_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT contact_details_some_check CHECK (
        phone IS NOT NULL OR email IS NOT NULL OR address IS NOT NULL OR notes IS NOT NULL
    )
);

-- +goose Down
DROP TABLE contact_details;
DROP INDEX contacts_related_to_idx;
ALTER TABLE contacts
    DROP COLUMN allergies,
    DROP COLUMN likes,
    DROP COLUMN as_their,
    DROP COLUMN related_to_id,
    DROP COLUMN contact_group;
