-- +goose Up
-- Movies: the order of answers against a Sync, kept in Postgres so every copy
-- of the server agrees and no clock is in it. An answer takes the next number
-- of movie_answers_seq on its film's note; a Sync reads the counter before it
-- reads Seerr, and at the swap keeps the films whose note is numbered above
-- it. movie_answer_swaps holds the start number of the last swap, so notes
-- are dropped only once a second later Sync has passed them.
CREATE SEQUENCE movie_answers_seq;

CREATE TABLE movie_answered (
    tmdb_key BIGINT PRIMARY KEY,
    number   BIGINT NOT NULL
);

CREATE TABLE movie_answer_swaps (
    only_row BOOLEAN PRIMARY KEY CHECK (only_row),
    began    BIGINT NOT NULL
);

-- +goose Down
DROP TABLE movie_answer_swaps;
DROP TABLE movie_answered;
DROP SEQUENCE movie_answers_seq;
