-- +goose Up
-- Movies: the film the family picked for a Friday. One row a Friday, so a
-- second pick for the same Friday replaces the first. The row is a short
-- reference to a cached film: it goes with its film (the 150 day purge). When
-- the person who picked is removed the pick stays and person_id is null;
-- whether the film is still at home is asked when the pick is read.
CREATE TABLE movie_friday (
    friday_on DATE        PRIMARY KEY CHECK (EXTRACT(ISODOW FROM friday_on) = 5),
    tmdb_key  BIGINT      NOT NULL REFERENCES movie_films (tmdb_key) ON DELETE CASCADE,
    person_id BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    picked_at TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE movie_friday;
