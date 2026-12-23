-- +goose Up
-- Movies: the media status Seerr gave a film on its last detail read (1
-- unknown, 2 pending, 3 processing, 4 partial, 5 available, and any other
-- number Seerr may add). NULL means Seerr sent no mediaInfo, which is a film
-- nobody has touched. A list write never changes it; only a detail read does.
ALTER TABLE movie_films ADD COLUMN media_status INT NULL CHECK (media_status >= 0);

-- +goose Down
ALTER TABLE movie_films DROP COLUMN media_status;
