-- +goose Up
ALTER TABLE idle_immich_photos
    ADD COLUMN focus_x    DOUBLE PRECISION CHECK (focus_x BETWEEN 0 AND 1),
    ADD COLUMN focus_y    DOUBLE PRECISION CHECK (focus_y BETWEEN 0 AND 1),
    ADD COLUMN focus_read BOOLEAN NOT NULL DEFAULT false,
    ADD CONSTRAINT idle_immich_photos_focus_pair CHECK ((focus_x IS NULL) = (focus_y IS NULL));

-- +goose Down
ALTER TABLE idle_immich_photos
    DROP CONSTRAINT idle_immich_photos_focus_pair,
    DROP COLUMN focus_read,
    DROP COLUMN focus_y,
    DROP COLUMN focus_x;
