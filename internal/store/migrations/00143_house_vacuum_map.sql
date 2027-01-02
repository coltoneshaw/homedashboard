-- +goose Up
-- House: the camera a parent picks as a vacuum's map. The pick is the
-- parent's: a read of Home Assistant never changes or drops it, and a camera
-- that is gone leaves it kept. A camera picked as a map is served only as
-- that vacuum's map, under the vacuum's rule, and leaves the cameras.
ALTER TABLE house_devices ADD COLUMN map_camera TEXT NULL
    CHECK (map_camera IS NULL OR length(map_camera) BETWEEN 3 AND 120);
ALTER TABLE house_devices ADD CONSTRAINT house_devices_map_only_vacuum
    CHECK (kind = 'vacuum' OR map_camera IS NULL);
CREATE UNIQUE INDEX house_devices_map_camera_idx ON house_devices (map_camera) WHERE map_camera IS NOT NULL;

-- +goose Down
DROP INDEX house_devices_map_camera_idx;
ALTER TABLE house_devices DROP CONSTRAINT house_devices_map_only_vacuum;
ALTER TABLE house_devices DROP COLUMN map_camera;
