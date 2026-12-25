-- Where a household is in first-time setup: its name, its people, this
-- screen, then done. A wall that has a screen already is done.

-- +goose Up
ALTER TABLE household_settings
    ADD COLUMN onboarding_step TEXT NOT NULL DEFAULT 'household'
        CONSTRAINT onboarding_step_known CHECK (onboarding_step IN ('household', 'family', 'screen', 'done'));

UPDATE household_settings SET onboarding_step = 'done' WHERE EXISTS (SELECT 1 FROM devices);

-- +goose Down
ALTER TABLE household_settings
    DROP COLUMN onboarding_step;
