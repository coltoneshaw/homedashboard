-- A notice can be for named people. "people" is read by a parent and by the
-- people named in notice_people, and by nobody else: not the bare wall and
-- not a brother or sister. A person who goes takes their row with them
-- (the store clears a people notice that is left with nobody). people_key is
-- the named ids, sorted, so the same set again changes the notice that is up
-- and another set is another notice.

-- +goose Up
ALTER TABLE notices DROP CONSTRAINT notices_audience_check;
ALTER TABLE notices
    ADD CONSTRAINT notices_audience_check CHECK (audience IN ('everyone', 'parents', 'people')),
    ADD COLUMN people_key TEXT NOT NULL DEFAULT '',
    ADD CONSTRAINT notices_people_key_check CHECK ((audience = 'people') = (people_key <> ''));

CREATE TABLE notice_people (
    notice_id BIGINT NOT NULL REFERENCES notices (id) ON DELETE CASCADE,
    person_id BIGINT NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    PRIMARY KEY (notice_id, person_id)
);
CREATE INDEX notice_people_person_idx ON notice_people (person_id);

DROP INDEX notices_up_idx;
CREATE UNIQUE INDEX notices_up_idx ON notices (type, subject, COALESCE(person_id, 0), audience, people_key)
    WHERE cleared_at IS NULL;

-- +goose Down
-- A people notice would become everyone's on the way down. Take every one
-- down first, and drop the rows that cannot repeat an everyone notice.
DELETE FROM notices WHERE audience = 'people';
DROP TABLE notice_people;

DROP INDEX notices_up_idx;
CREATE UNIQUE INDEX notices_up_idx ON notices (type, subject, COALESCE(person_id, 0), audience)
    WHERE cleared_at IS NULL;
ALTER TABLE notices DROP CONSTRAINT notices_people_key_check;
ALTER TABLE notices DROP COLUMN people_key;
ALTER TABLE notices DROP CONSTRAINT notices_audience_check;
ALTER TABLE notices ADD CONSTRAINT notices_audience_check CHECK (audience IN ('everyone', 'parents'));
