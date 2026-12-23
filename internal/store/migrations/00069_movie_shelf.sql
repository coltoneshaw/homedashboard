-- +goose Up
-- Movies: which films are on a shelf and in what order, as the last good Sync
-- read them. A film leaving Seerr's list leaves the shelf; its row in
-- movie_films stays for the purge. The shelf's rows go with the film if the
-- purge deletes it.
CREATE TABLE movie_shelves (
    shelf_key TEXT PRIMARY KEY CHECK (shelf_key IN ('new')),
    synced_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE movie_shelf_films (
    shelf_key TEXT NOT NULL REFERENCES movie_shelves (shelf_key) ON DELETE CASCADE,
    position  INT NOT NULL CHECK (position >= 0),
    tmdb_key  BIGINT NOT NULL REFERENCES movie_films (tmdb_key) ON DELETE CASCADE,
    PRIMARY KEY (shelf_key, tmdb_key),
    UNIQUE (shelf_key, position)
);

-- +goose Down
DROP TABLE movie_shelf_films;
DROP TABLE movie_shelves;
