-- +goose Up
-- House: the rooms a vacuum cleans. house_areas is every area Home Assistant
-- names, by its own id; an area it stops naming is marked gone and kept, so a
-- parent's ticks come back with it. house_vacuum_rooms is a parent's ticks:
-- the areas a vacuum offers to clean. A read of Home Assistant never deletes
-- or changes a tick; only a parent does, or the first real sync that takes
-- the seeded house away.
CREATE TABLE house_areas (
    area_key   TEXT        PRIMARY KEY CHECK (length(area_key) BETWEEN 1 AND 120),
    name       TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 80),
    is_gone    BOOLEAN     NOT NULL DEFAULT FALSE,
    is_sample  BOOLEAN     NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE house_vacuum_rooms (
    vacuum_key TEXT NOT NULL REFERENCES house_devices (entity_key) ON DELETE CASCADE,
    area_key   TEXT NOT NULL REFERENCES house_areas (area_key) ON DELETE CASCADE,
    PRIMARY KEY (vacuum_key, area_key)
);
CREATE INDEX house_vacuum_rooms_area_idx ON house_vacuum_rooms (area_key);

-- Whether a vacuum says it cleans areas (its clean-area feature), and the
-- names of the rooms last asked of it, kept while it cleans or is paused.
ALTER TABLE house_devices ADD COLUMN can_clean_rooms BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE house_devices ADD COLUMN asked_rooms TEXT[] NULL;
ALTER TABLE house_devices ADD CONSTRAINT house_devices_vacuum_rooms_check
    CHECK (kind = 'vacuum' OR (NOT can_clean_rooms AND asked_rooms IS NULL));
ALTER TABLE house_devices ADD CONSTRAINT house_devices_asked_rooms_check
    CHECK (asked_rooms IS NULL OR cardinality(asked_rooms) BETWEEN 1 AND 50);

-- +goose Down
ALTER TABLE house_devices DROP CONSTRAINT house_devices_asked_rooms_check;
ALTER TABLE house_devices DROP CONSTRAINT house_devices_vacuum_rooms_check;
ALTER TABLE house_devices DROP COLUMN asked_rooms;
ALTER TABLE house_devices DROP COLUMN can_clean_rooms;
DROP TABLE house_vacuum_rooms;
DROP TABLE house_areas;
