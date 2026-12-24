-- +goose Up
ALTER TABLE idle_immich_photos
    ADD COLUMN focus_x    DOUBLE PRECISION CHECK (focus_x BETWEEN 0 AND 1),
    ADD COLUMN focus_y    DOUBLE PRECISION CHECK (focus_y BETWEEN 0 AND 1),
    ADD COLUMN focus_read BOOLEAN NOT NULL DEFAULT false,
    ADD CONSTRAINT idle_immich_photos_focus_pair CHECK ((focus_x IS NULL) = (focus_y IS NULL));

ALTER TABLE idle_immich_albums
    ADD COLUMN faces_refused BOOLEAN NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE idle_immich_albums DROP COLUMN faces_refused;

ALTER TABLE idle_immich_photos
    DROP CONSTRAINT idle_immich_photos_focus_pair,
    DROP COLUMN focus_read,
    DROP COLUMN focus_y,
    DROP COLUMN focus_x;
