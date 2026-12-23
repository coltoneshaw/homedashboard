-- +goose Up
-- Movies: what the module remembers about a film, from Seerr. A row is a cache
-- and not the family's own data: the purge deletes rows older than 150 days
-- (movies.purge), except any a later table points at. A table that does
-- point at movie_films must say ON DELETE RESTRICT, which is what protects its
-- film from the purge.
--
-- age is derived from certification and adult (internal/movies/age.go) and is
-- what Visibility is asked about. is_sample marks rows a dev seed wrote.
CREATE TABLE movie_films (
    tmdb_key           BIGINT      PRIMARY KEY CHECK (tmdb_key > 0),
    title             TEXT        NOT NULL CHECK (char_length(title) BETWEEN 1 AND 300),
    release_date      DATE        NULL,
    runtime_min       INT         NULL CHECK (runtime_min >= 0),
    certification     TEXT        NULL CHECK (char_length(certification) <= 8),
    age               TEXT        NOT NULL CHECK (age IN ('everyone', 'sevenUp', 'grownUps')),
    adult             BOOLEAN     NOT NULL DEFAULT FALSE,
    overview          TEXT        NULL CHECK (char_length(overview) <= 2000),
    poster_path       TEXT        NULL CHECK (poster_path ~ '^/[A-Za-z0-9]{1,64}\.jpg$'),
    fetched_at        TIMESTAMPTZ NOT NULL,
    detail_fetched_at TIMESTAMPTZ NULL,
    is_sample         BOOLEAN     NOT NULL DEFAULT FALSE
);
CREATE INDEX movie_films_fetched_idx ON movie_films (fetched_at);

-- A poster is kept so the wall never links to an outside image host. Seerr
-- answers image/jpg; the module stores image/jpeg.
CREATE TABLE movie_posters (
    tmdb_key      BIGINT      PRIMARY KEY REFERENCES movie_films (tmdb_key) ON DELETE CASCADE,
    poster_path  TEXT        NOT NULL CHECK (poster_path ~ '^/[A-Za-z0-9]{1,64}\.jpg$'),
    content_type TEXT        NOT NULL CHECK (content_type IN ('image/jpeg')),
    bytes        BYTEA       NOT NULL CHECK (octet_length(bytes) <= 2097152),
    fetched_at   TIMESTAMPTZ NOT NULL
);
CREATE INDEX movie_posters_fetched_idx ON movie_posters (fetched_at);

-- +goose Down
DROP TABLE movie_posters;
DROP TABLE movie_films;
