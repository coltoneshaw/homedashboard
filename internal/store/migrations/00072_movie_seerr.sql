-- +goose Up
-- Movies: what Seerr says about each film's request, as the last good Sync
-- read it: at home, on its way, waiting for a yes, or declined. A film Seerr
-- no longer lists loses its row here and falls back to what its media status
-- said; its film row stays for the purge. The three read times join the New
-- releases shelf's in movie_shelves.
ALTER TABLE movie_shelves DROP CONSTRAINT movie_shelves_shelf_key_check;
ALTER TABLE movie_shelves ADD CONSTRAINT movie_shelves_shelf_key_check
    CHECK (shelf_key IN ('new', 'home', 'waiting', 'coming'));

CREATE TABLE movie_seerr_films (
    tmdb_key     BIGINT PRIMARY KEY REFERENCES movie_films (tmdb_key) ON DELETE CASCADE,
    state        TEXT NOT NULL CHECK (state IN ('home', 'waiting', 'coming', 'declined')),
    seerr_status TEXT NOT NULL CHECK (seerr_status IN ('available', 'pendingApproval', 'approved', 'declined', 'failed')),
    -- The Seerr user's name, plain text; never an email. Null for a film
    -- nobody asked for.
    asked_by_name TEXT CHECK (asked_by_name IS NULL OR char_length(asked_by_name) BETWEEN 1 AND 100),
    position     INT NOT NULL CHECK (position >= 0),
    CHECK ((state = 'declined') = (seerr_status = 'declined')),
    CHECK ((state = 'home') = (seerr_status = 'available'))
);
CREATE INDEX movie_seerr_films_state_idx ON movie_seerr_films (state, position);

-- Library films the last runs have not read in full yet. Each run reads up
-- to its bound of them, so a large library fills over five minute runs
-- instead of waiting for the hourly library read. No film row, so no key.
-- attempts counts the full reads of a film that failed, and tried_at is when
-- the last one did: a film that fails three times is parked, not read again
-- until a library read confirms it is still there.
CREATE TABLE movie_seerr_unread (
    tmdb_key BIGINT PRIMARY KEY CHECK (tmdb_key > 0),
    position INT NOT NULL CHECK (position >= 0),
    attempts INT NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    tried_at TIMESTAMPTZ
);

-- +goose Down
DROP TABLE movie_seerr_unread;
DROP TABLE movie_seerr_films;
DELETE FROM movie_shelves WHERE shelf_key <> 'new';
ALTER TABLE movie_shelves DROP CONSTRAINT movie_shelves_shelf_key_check;
ALTER TABLE movie_shelves ADD CONSTRAINT movie_shelves_shelf_key_check CHECK (shelf_key IN ('new'));
