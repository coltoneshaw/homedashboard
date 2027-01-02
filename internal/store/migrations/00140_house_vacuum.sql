-- +goose Up
-- House: a robot vacuum, read from Home Assistant's vacuum.* entities. Its
-- state is Home Assistant's own set, with unreachable for one Home Assistant
-- cannot reach; level is its battery, zero to a hundred, when Home Assistant
-- gives one.
ALTER TABLE house_devices ADD COLUMN state TEXT NULL
    CHECK (state IN ('docked', 'cleaning', 'paused', 'returning', 'idle', 'error', 'unreachable'));
ALTER TABLE house_devices DROP CONSTRAINT house_devices_kind_check;
ALTER TABLE house_devices ADD CONSTRAINT house_devices_kind_check
    CHECK (kind IN ('light', 'scene', 'speaker', 'camera', 'lock', 'garage', 'climate', 'washer', 'dryer', 'bins', 'vacuum'));
ALTER TABLE house_devices ADD CONSTRAINT house_devices_vacuum_state_check
    CHECK ((kind = 'vacuum') = (state IS NOT NULL));
ALTER TABLE house_devices ADD CONSTRAINT house_devices_vacuum_battery_check
    CHECK (kind <> 'vacuum' OR level IS NULL OR level BETWEEN 0 AND 100);

-- +goose Down
DELETE FROM house_devices WHERE kind = 'vacuum';
ALTER TABLE house_devices DROP CONSTRAINT house_devices_vacuum_battery_check;
ALTER TABLE house_devices DROP CONSTRAINT house_devices_vacuum_state_check;
ALTER TABLE house_devices DROP CONSTRAINT house_devices_kind_check;
ALTER TABLE house_devices ADD CONSTRAINT house_devices_kind_check
    CHECK (kind IN ('light', 'scene', 'speaker', 'camera', 'lock', 'garage', 'climate', 'washer', 'dryer', 'bins'));
ALTER TABLE house_devices DROP COLUMN state;
