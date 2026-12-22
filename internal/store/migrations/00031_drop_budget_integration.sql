-- The YNAB integration was keyed `budget` before it was keyed `ynab`. A
-- connection made under the old key is a sealed, still-valid YNAB refresh
-- token that nothing declares any more, so Admin can neither show nor
-- disconnect it. Delete it. A database that never had `budget` has nothing
-- to delete. Rows that point at an account (the fetch log, calendar feeds)
-- are set to NULL by their own foreign keys.

-- +goose Up
DELETE FROM integration_accounts WHERE integration_key = 'budget';
DELETE FROM integration_authorizations WHERE integration_key = 'budget';
DELETE FROM integrations WHERE integration_key = 'budget';

-- +goose Down
-- Deleted connections and their tokens are not restored; a parent connects again.
SELECT 1;
