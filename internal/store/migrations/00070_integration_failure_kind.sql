-- Why the last try at an outside system failed, as a kind Admin can tell
-- apart: the key was not accepted, the key lacks a permission (and which),
-- or the system did not answer. '' while it has not failed.

-- +goose Up
ALTER TABLE integrations
    ADD COLUMN failure_kind    TEXT NOT NULL DEFAULT ''
        CHECK (failure_kind IN ('', 'wrongKey', 'missingPermission', 'unreachable')),
    ADD COLUMN failure_missing TEXT NOT NULL DEFAULT ''
        CHECK (failure_missing = '' OR failure_missing ~ '^[a-z]{1,32}\.[a-z]{1,32}$');

-- +goose Down
ALTER TABLE integrations DROP COLUMN failure_missing, DROP COLUMN failure_kind;
