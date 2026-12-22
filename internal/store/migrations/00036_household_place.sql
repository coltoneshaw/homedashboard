-- Where the household is, for sunrise and sunset on the Clock tile. A parent
-- enters it in Admin; it is never in code or in the repository. Both are
-- empty until then, and the sun times are then not served. Stored in millionths
-- of a degree (about a tenth of a metre): the scheme keeps fractions out of
-- the schema.

-- +goose Up
ALTER TABLE household_settings
    ADD COLUMN latitude_microdeg  INT CHECK (latitude_microdeg  BETWEEN  -90000000 AND  90000000),
    ADD COLUMN longitude_microdeg INT CHECK (longitude_microdeg BETWEEN -180000000 AND 180000000),
    ADD CONSTRAINT household_place_whole CHECK ((latitude_microdeg IS NULL) = (longitude_microdeg IS NULL));

-- +goose Down
ALTER TABLE household_settings
    DROP CONSTRAINT household_place_whole,
    DROP COLUMN latitude_microdeg,
    DROP COLUMN longitude_microdeg;
