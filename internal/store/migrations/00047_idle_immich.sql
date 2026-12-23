-- What the idle wall keeps of an Immich album between reads: the one album
-- the module's `album` setting names (one row, found or not) and its photos in
-- the album's own order. Only ids, sizes, a color and a version: never bytes
-- and never an address or a key. The hourly sync replaces both.

-- +goose Up
CREATE TABLE idle_immich_albums (
    id        SMALLINT    PRIMARY KEY CHECK (id = 1),
    found     BOOLEAN     NOT NULL,
    album_id  TEXT        NOT NULL CHECK (album_id ~ '^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$' OR album_id = ''),
    name      TEXT        NOT NULL CHECK (char_length(name) <= 200),
    synced_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE idle_immich_photos (
    asset_id   TEXT PRIMARY KEY CHECK (asset_id ~ '^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$'),
    sort_order INT  NOT NULL CHECK (sort_order >= 0),
    width      INT  NOT NULL CHECK (width > 0),
    height     INT  NOT NULL CHECK (height > 0),
    color      TEXT NOT NULL CHECK (color ~ '^#[0-9a-f]{6}$'),
    version    TEXT NOT NULL CHECK (char_length(version) <= 200)
);

CREATE INDEX idle_immich_photos_order_idx ON idle_immich_photos (sort_order);

-- +goose Down
DROP TABLE idle_immich_photos;
DROP TABLE idle_immich_albums;
