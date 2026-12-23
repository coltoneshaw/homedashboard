-- +goose Up
-- Recipe photos. Mealie names a recipe's picture by a short token that it
-- changes when the picture changes: image_token is that token as the sync last
-- read it, '' for a recipe with no picture. The bytes are kept on first ask in
-- meal_recipe_images, one row for each of two sizes (card is Mealie's
-- min-original, full its original), with the token they were fetched under,
-- and only a JPEG or a WebP of at most 2 MiB is kept. The screen asks by the
-- token, so a new picture is a new address.
ALTER TABLE meal_recipes
    ADD COLUMN image_token TEXT NOT NULL DEFAULT '' CHECK (image_token ~ '^[A-Za-z0-9_-]{0,64}$');

CREATE TABLE meal_recipe_images (
    recipe_id    BIGINT      NOT NULL REFERENCES meal_recipes (id) ON DELETE CASCADE,
    size         TEXT        NOT NULL CHECK (size IN ('card', 'full')),
    token        TEXT        NOT NULL CHECK (token ~ '^[A-Za-z0-9_-]{1,64}$'),
    content_type TEXT        NOT NULL CHECK (content_type IN ('image/jpeg', 'image/webp')),
    bytes        BYTEA       NOT NULL CHECK (octet_length(bytes) BETWEEN 1 AND 2097152),
    fetched_at   TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (recipe_id, size)
);

-- +goose Down
DROP TABLE meal_recipe_images;
ALTER TABLE meal_recipes DROP COLUMN image_token;
