-- +goose Up
-- Movies: which person a Seerr user is, so a request made in Seerr shows that
-- person's face. A person may have several Seerr users; a Seerr user has one
-- person. The row goes with the person.
CREATE TABLE movie_seerr_people (
    seerr_user BIGINT PRIMARY KEY CHECK (seerr_user > 0),
    person_id  BIGINT NOT NULL REFERENCES people (id) ON DELETE CASCADE
);
CREATE INDEX movie_seerr_people_person_id_idx ON movie_seerr_people (person_id);

-- The Seerr user a mirrored request was filed by, read with the request, so
-- the mapping is applied when the film is read and a change shows at once.
ALTER TABLE movie_seerr_films ADD COLUMN asked_seerr_user BIGINT NULL CHECK (asked_seerr_user > 0);

-- +goose Down
ALTER TABLE movie_seerr_films DROP COLUMN asked_seerr_user;
DROP TABLE movie_seerr_people;
