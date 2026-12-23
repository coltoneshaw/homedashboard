-- A connected outside system can wait for a parent to choose something
-- before it can be read (which budget): the setting's key and a sentence,
-- '' while it waits for nothing. It is a state, not a failure, so it has its
-- own columns. The kinds of failure are spelled snake_case now, as every
-- other integration state is: stored values are rewritten, the check follows.

-- +goose Up
ALTER TABLE integrations
    ADD COLUMN needs_field   TEXT NOT NULL DEFAULT ''
        CHECK (needs_field = '' OR needs_field ~ '^[a-z][a-z0-9_]{0,39}$'),
    ADD COLUMN needs_message TEXT NOT NULL DEFAULT ''
        CHECK ((needs_field = '') = (needs_message = '')),
    ADD CONSTRAINT integrations_needs_not_failing CHECK (needs_field = '' OR failure = '');

ALTER TABLE integrations DROP CONSTRAINT integrations_failure_kind_check;
UPDATE integrations SET failure_kind = CASE failure_kind
    WHEN 'wrongKey' THEN 'wrong_key'
    WHEN 'missingPermission' THEN 'missing_permission'
    ELSE failure_kind END;
ALTER TABLE integrations ADD CONSTRAINT integrations_failure_kind_check
    CHECK (failure_kind IN ('', 'wrong_key', 'missing_permission', 'unreachable'));

-- +goose Down
ALTER TABLE integrations DROP CONSTRAINT integrations_failure_kind_check;
UPDATE integrations SET failure_kind = CASE failure_kind
    WHEN 'wrong_key' THEN 'wrongKey'
    WHEN 'missing_permission' THEN 'missingPermission'
    ELSE failure_kind END;
ALTER TABLE integrations ADD CONSTRAINT integrations_failure_kind_check
    CHECK (failure_kind IN ('', 'wrongKey', 'missingPermission', 'unreachable'));

ALTER TABLE integrations
    DROP CONSTRAINT integrations_needs_not_failing,
    DROP COLUMN needs_message, DROP COLUMN needs_field;
