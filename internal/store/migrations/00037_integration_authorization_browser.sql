-- +goose Up
-- The hash of a second random value, kept in a cookie in the browser that
-- began connecting. The callback must bring both. Null for questions that
-- were out before this existed; they lapse within ten minutes.
ALTER TABLE integration_authorizations ADD COLUMN browser_hash TEXT;

-- +goose Down
ALTER TABLE integration_authorizations DROP COLUMN browser_hash;
