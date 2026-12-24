-- +goose Up
-- House: what Home Assistant says the house is doing, kept so the screens read
-- without asking it. One row a thing: a light, a scene, a speaker, a camera,
-- a door lock, the garage, the heating and the three signals the laundry
-- room and the curb give. The sync writes them; a thing it stops saying is
-- marked gone and not deleted, so a parent's choice outlives it; a change made at the wall goes
-- to Home Assistant first and lands here only when it took.
CREATE TABLE house_devices (
    entity_key  TEXT        PRIMARY KEY CHECK (length(entity_key) BETWEEN 3 AND 120),
    kind        TEXT        NOT NULL CHECK (kind IN ('light', 'scene', 'speaker', 'camera', 'lock', 'garage', 'climate', 'washer', 'dryer', 'bins')),
    name        TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 80),
    -- A light's or speaker's room, as Home Assistant's area names it: the name
    -- for the screen and a lower-case key for the address.
    room_key    TEXT        NULL CHECK (room_key ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND length(room_key) <= 80),
    room_name   TEXT        NULL CHECK (length(room_name) BETWEEN 1 AND 80),
    -- On for a light, locked for a lock, open for the garage, playing for a
    -- speaker; for the signals, that the washer waits, the dryer runs and the
-- bins are out. False for a thing of another kind.
    is_on       BOOLEAN     NOT NULL,
    -- A speaker's volume, zero to a hundred; the heat a climate is set to;
    -- the minutes a running dryer has left.
    level       INT         NULL CHECK (level BETWEEN 0 AND 1000),
    -- Degrees inside, for a climate.
    inside      INT         NULL CHECK (inside BETWEEN -50 AND 150),
    track       TEXT        NULL CHECK (length(track) <= 200),
    artist      TEXT        NULL CHECK (length(artist) <= 200),
    -- Whether a change to it asks for a parent's PIN. A parent chooses, thing
    -- by thing; the sync gives a new one the kind's usual answer and never
    -- changes it after.
    needs_pin   BOOLEAN     NOT NULL,
    -- house_hub.changes when a change made here last reached this row: the
    -- sync leaves a row alone when its read began before that.
    changed_gen BIGINT      NOT NULL DEFAULT 0,
    -- The range the heating may be set to, from Home Assistant's own min and
    -- max for it.
    range_low   INT         NULL CHECK (range_low BETWEEN -50 AND 150),
    range_high  INT         NULL CHECK (range_high BETWEEN -50 AND 150),
    -- Home Assistant stopped saying it. The row stays, hidden from every
    -- read, so a parent's choice comes back with the thing.
    is_gone     BOOLEAN     NOT NULL DEFAULT FALSE,
    is_sample   BOOLEAN     NOT NULL DEFAULT FALSE,
    updated_at  TIMESTAMPTZ NOT NULL,
    CHECK ((kind IN ('light', 'speaker')) = (room_key IS NOT NULL)),
    CHECK ((room_key IS NULL) = (room_name IS NULL)),
    CHECK (kind <> 'climate' OR (level IS NOT NULL AND inside IS NOT NULL)),
    CHECK ((kind = 'climate') = (range_low IS NOT NULL AND range_high IS NOT NULL)),
    CHECK (range_low IS NULL OR range_low <= range_high),
    CHECK (kind <> 'speaker' OR level IS NOT NULL)
);
CREATE INDEX house_devices_kind_idx ON house_devices (kind, name, entity_key);

-- One row: how many changes made here have reached Home Assistant, and when
-- the sync last read it.
CREATE TABLE house_hub (
    id        SMALLINT    PRIMARY KEY CHECK (id = 1),
    changes   BIGINT      NOT NULL,
    synced_at TIMESTAMPTZ NULL
);
INSERT INTO house_hub (id, changes) VALUES (1, 0);

-- +goose Down
DROP TABLE house_hub;
DROP TABLE house_devices;
