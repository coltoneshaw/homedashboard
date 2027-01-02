-- +goose Up
-- A Home Assistant link token (docs/house-link.md section 19): a service
-- token of its own scope, at most one live, that reaches only the link's two
-- routes. It keeps who made it, for Admin. It is not an ordinary token, so
-- its name does not count against theirs.
ALTER TABLE api_tokens DROP CONSTRAINT api_tokens_scope_check;
ALTER TABLE api_tokens ADD CONSTRAINT api_tokens_scope_check
    CHECK (scope IN ('read', 'write', 'admin', 'homeassistant'));
ALTER TABLE api_tokens ADD COLUMN created_by_id BIGINT NULL REFERENCES people (id) ON DELETE SET NULL;
ALTER TABLE api_tokens ADD CONSTRAINT api_tokens_created_by_check
    CHECK (created_by_id IS NULL OR scope = 'homeassistant');
CREATE UNIQUE INDEX api_tokens_homeassistant_live_key ON api_tokens (scope)
    WHERE scope = 'homeassistant' AND revoked_at IS NULL;
DROP INDEX api_tokens_name_live_key;
CREATE UNIQUE INDEX api_tokens_name_live_key ON api_tokens (name)
    WHERE revoked_at IS NULL AND scope <> 'homeassistant';

-- +goose Down
-- A Home Assistant link token cannot stay under the old scopes: it goes, and
-- a parent makes a new one after the next upgrade.
DELETE FROM api_tokens WHERE scope = 'homeassistant';
DROP INDEX api_tokens_name_live_key;
CREATE UNIQUE INDEX api_tokens_name_live_key ON api_tokens (name) WHERE revoked_at IS NULL;
DROP INDEX api_tokens_homeassistant_live_key;
ALTER TABLE api_tokens DROP CONSTRAINT api_tokens_created_by_check;
ALTER TABLE api_tokens DROP COLUMN created_by_id;
ALTER TABLE api_tokens DROP CONSTRAINT api_tokens_scope_check;
ALTER TABLE api_tokens ADD CONSTRAINT api_tokens_scope_check CHECK (scope IN ('read', 'write', 'admin'));
