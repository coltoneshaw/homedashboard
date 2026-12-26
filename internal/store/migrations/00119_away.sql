-- +goose Up
-- Away mode: the household is away while away_at is set, so one column
-- says it and nothing can disagree with it. away_by_id is the parent who turned
-- it on, null for a household sign-in linked to nobody.
ALTER TABLE household_settings
    ADD COLUMN away_at TIMESTAMPTZ NULL,
    ADD COLUMN away_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL,
    ADD CONSTRAINT household_settings_away_by_id_check CHECK (away_by_id IS NULL OR away_at IS NOT NULL);

-- +goose Down
ALTER TABLE household_settings
    DROP CONSTRAINT household_settings_away_by_id_check,
    DROP COLUMN away_by_id,
    DROP COLUMN away_at;
