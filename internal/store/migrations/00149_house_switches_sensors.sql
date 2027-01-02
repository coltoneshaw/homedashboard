-- +goose Up
-- Switches (switch.* and input_boolean.*) and sensors (sensor.* and
-- binary_sensor.* of the classes the house knows). A switch is on or off and
-- asks for the PIN as a parent chooses. A sensor is read only: what it
-- measures, a reading with its unit, or yes or no in is_on. Both carry the
-- room of their area when Home Assistant gives one, and either may be
-- unreachable.
ALTER TABLE house_devices ADD COLUMN what TEXT NULL CHECK (what IN
    ('temperature', 'humidity', 'battery', 'power', 'light_level', 'air', 'door', 'window', 'motion', 'leak', 'smoke', 'other'));
ALTER TABLE house_devices ADD COLUMN reading TEXT NULL CHECK (reading ~ '^-?[0-9]{1,12}(\.[0-9])?$');
ALTER TABLE house_devices ADD COLUMN unit TEXT NULL CHECK (length(unit) BETWEEN 1 AND 16);
ALTER TABLE house_devices ADD CONSTRAINT house_devices_sensor_check
    CHECK ((kind = 'sensor') = (what IS NOT NULL) AND (kind = 'sensor' OR (reading IS NULL AND unit IS NULL)));

ALTER TABLE house_devices DROP CONSTRAINT house_devices_kind_check;
ALTER TABLE house_devices ADD CONSTRAINT house_devices_kind_check
    CHECK (kind IN ('light', 'scene', 'speaker', 'camera', 'lock', 'garage', 'climate', 'washer', 'dryer', 'bins', 'vacuum', 'switch', 'sensor'));

-- A light and a speaker always have a room ("Other" without an area); a
-- switch or a sensor has one only when its area does; nothing else has one.
ALTER TABLE house_devices DROP CONSTRAINT house_devices_check;
ALTER TABLE house_devices ADD CONSTRAINT house_devices_room_check CHECK (
    CASE WHEN kind IN ('light', 'speaker') THEN room_key IS NOT NULL
    WHEN kind IN ('switch', 'sensor') THEN TRUE
    ELSE room_key IS NULL END);

ALTER TABLE house_devices DROP CONSTRAINT house_devices_kind_state_check;
ALTER TABLE house_devices ADD CONSTRAINT house_devices_kind_state_check CHECK (
    CASE WHEN kind = 'vacuum' THEN state IS NOT NULL
    ELSE state IS NULL OR (state = 'unreachable' AND kind IN ('light', 'speaker', 'lock', 'garage', 'climate', 'switch', 'sensor'))
    END);

-- +goose Down
-- Switches and sensors go, with a parent's PIN choice on each switch; the
-- next read under the old code does not bring them back.
DELETE FROM house_devices WHERE kind IN ('switch', 'sensor');
ALTER TABLE house_devices DROP CONSTRAINT house_devices_kind_state_check;
ALTER TABLE house_devices ADD CONSTRAINT house_devices_kind_state_check CHECK (
    CASE WHEN kind = 'vacuum' THEN state IS NOT NULL
    ELSE state IS NULL OR (state = 'unreachable' AND kind IN ('light', 'speaker', 'lock', 'garage', 'climate'))
    END);
ALTER TABLE house_devices DROP CONSTRAINT house_devices_room_check;
ALTER TABLE house_devices ADD CONSTRAINT house_devices_check
    CHECK ((kind IN ('light', 'speaker')) = (room_key IS NOT NULL));
ALTER TABLE house_devices DROP CONSTRAINT house_devices_kind_check;
ALTER TABLE house_devices ADD CONSTRAINT house_devices_kind_check
    CHECK (kind IN ('light', 'scene', 'speaker', 'camera', 'lock', 'garage', 'climate', 'washer', 'dryer', 'bins', 'vacuum'));
ALTER TABLE house_devices DROP CONSTRAINT house_devices_sensor_check;
ALTER TABLE house_devices DROP COLUMN unit;
ALTER TABLE house_devices DROP COLUMN reading;
ALTER TABLE house_devices DROP COLUMN what;
