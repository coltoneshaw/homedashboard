-- +goose Up
-- Movies: when each film was last answered (yes or no), so a Sync that began
-- reading Seerr before the answer does not put its older read over it, on any
-- copy of the server. Rows older than the oldest running Sync are removed by
-- the next Sync.
CREATE TABLE movie_answered (
    tmdb_key    BIGINT PRIMARY KEY,
    answered_at TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE movie_answered;
