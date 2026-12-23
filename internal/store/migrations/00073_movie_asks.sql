-- +goose Up
-- Movies: who at the wall asked for a film. Seerr sees one shared user for
-- every ask, so the person is kept here, beside what Seerr says. A bare wall
-- asks as nobody: asked_by is null. The row goes with its film and with the
-- person; the request itself is Seerr's, read back by the Sync.
CREATE TABLE movie_asks (
    tmdb_key         BIGINT      PRIMARY KEY REFERENCES movie_films (tmdb_key) ON DELETE CASCADE,
    asked_by         BIGINT      NULL REFERENCES people (id) ON DELETE CASCADE,
    asked_at         TIMESTAMPTZ NOT NULL,
    seerr_request_id BIGINT      NULL CHECK (seerr_request_id > 0)
);

-- The Seerr request each set row comes from, so a later change can approve or
-- decline it by that id. Null for a film that is at home with no request.
ALTER TABLE movie_seerr_films ADD COLUMN seerr_request_id BIGINT NULL CHECK (seerr_request_id > 0);

-- +goose Down
ALTER TABLE movie_seerr_films DROP COLUMN seerr_request_id;
DROP TABLE movie_asks;
