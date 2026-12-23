-- How bright the idle wall plays its photos, as a percent: 100 is full
-- brightness, 10 the darkest. It lives in the idle module's settings object,
-- so the schema holds the range there. Rows saved before this get 40, the
-- default.

-- +goose Up
UPDATE module_settings SET settings = jsonb_set(settings, '{dimPercent}', '40') WHERE module_id = 'idle';

ALTER TABLE module_settings ADD CONSTRAINT module_settings_idle_dim_percent CHECK (
    module_id <> 'idle'
    OR NOT (settings ? 'dimPercent')
    OR (jsonb_typeof(settings -> 'dimPercent') = 'number'
        AND (settings ->> 'dimPercent')::numeric BETWEEN 10 AND 100
        AND (settings ->> 'dimPercent')::numeric = trunc((settings ->> 'dimPercent')::numeric))
);

-- +goose Down
ALTER TABLE module_settings DROP CONSTRAINT module_settings_idle_dim_percent;
UPDATE module_settings SET settings = settings - 'dimPercent' WHERE module_id = 'idle';
