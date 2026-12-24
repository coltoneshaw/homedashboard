-- +goose Up
-- A locked rule is one a module asked for when it made the thing (kit.Show):
-- the thing is for the parents alone and no parent can open it to anyone
-- else in Admin. Only a rule for the parents can be locked.
ALTER TABLE visibility_rules
    ADD COLUMN locked BOOLEAN NOT NULL DEFAULT false,
    ADD CONSTRAINT visibility_rules_locked_parents CHECK (NOT locked OR audience = 'parents');

-- +goose Down
ALTER TABLE visibility_rules
    DROP CONSTRAINT visibility_rules_locked_parents,
    DROP COLUMN locked;
