-- +goose Up
-- A light, speaker, door, the garage or the heating Home Assistant cannot
-- reach keeps state 'unreachable', not off or unlocked. Any other state
-- stays the vacuum's alone. A thermostat that cannot be reached may have no
-- numbers, since Home Assistant drops them.
ALTER TABLE house_devices DROP CONSTRAINT house_devices_vacuum_state_check;
ALTER TABLE house_devices ADD CONSTRAINT house_devices_kind_state_check CHECK (
    CASE WHEN kind = 'vacuum' THEN state IS NOT NULL
    ELSE state IS NULL OR (state = 'unreachable' AND kind IN ('light', 'speaker', 'lock', 'garage', 'climate'))
    END);
ALTER TABLE house_devices DROP CONSTRAINT house_devices_check2;
ALTER TABLE house_devices ADD CONSTRAINT house_devices_climate_numbers_check
    CHECK (kind <> 'climate' OR state IS NOT DISTINCT FROM 'unreachable' OR (level IS NOT NULL AND inside IS NOT NULL));

-- +goose Down
-- A thermostat kept with no numbers cannot stay under the old rule; the next
-- read brings it back, asking for the PIN as a new one does.
DELETE FROM house_devices WHERE kind = 'climate' AND (level IS NULL OR inside IS NULL);
UPDATE house_devices SET state = NULL WHERE kind <> 'vacuum';
ALTER TABLE house_devices DROP CONSTRAINT house_devices_climate_numbers_check;
ALTER TABLE house_devices ADD CONSTRAINT house_devices_check2
    CHECK (kind <> 'climate' OR (level IS NOT NULL AND inside IS NOT NULL));
ALTER TABLE house_devices DROP CONSTRAINT house_devices_kind_state_check;
ALTER TABLE house_devices ADD CONSTRAINT house_devices_vacuum_state_check
    CHECK ((kind = 'vacuum') = (state IS NOT NULL));
