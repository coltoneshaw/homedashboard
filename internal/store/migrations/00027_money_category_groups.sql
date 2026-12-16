-- A group of budget categories has an id of its own in the budget app, and
-- it stays the same when the group is renamed. Who sees a group is a rule
-- kept under that id, so it is kept here beside the group's name. It is ''
-- for a month read before this, until the next read of that month fills it.

-- +goose Up
ALTER TABLE money_categories
    ADD COLUMN group_ref TEXT NOT NULL DEFAULT '' CHECK (length(group_ref) <= 100);

-- +goose Down
ALTER TABLE money_categories DROP COLUMN group_ref;
