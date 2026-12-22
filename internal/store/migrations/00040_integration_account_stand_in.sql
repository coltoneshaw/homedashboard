-- A connection made against a stand-in for an outside system (MOCK_YNAB_URL)
-- is marked, so it is never taken for a real one: a stand-in's token is not
-- sent to the real system, and a real one is not sent to the stand-in.

-- +goose Up
ALTER TABLE integration_accounts ADD COLUMN stand_in BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE integration_accounts DROP COLUMN stand_in;
