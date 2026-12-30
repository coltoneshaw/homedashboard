-- A made board can be put away and can be held by a module. Put away
-- (archived_at) is gone from the list of made boards and the dock, still
-- readable by its key, and arranged by nobody. Held (module) is a board a
-- module made for one of its own things, such as a project's: the module
-- names it, puts it away and brings it back, and the made-board routes do not
-- rename or remove it.
--
-- under_thing, on a held board and on a list of a kind its module manages,
-- is the module's thing it sits under (a project's 'projects.<id>'): who sees
-- it is who sees that thing, and it has no rule of its own. It names a thing
-- of the module that holds it, never another's.

-- +goose Up
ALTER TABLE made_boards
    ADD COLUMN archived_at TIMESTAMPTZ NULL,
    ADD COLUMN module      TEXT        NULL CHECK (module ~ '^[a-z][a-z0-9]{0,29}$'),
    ADD COLUMN under_thing TEXT        NULL,
    ADD CONSTRAINT made_boards_under_own_thing
        CHECK (under_thing IS NULL OR (module IS NOT NULL AND starts_with(under_thing, module || '.')));

ALTER TABLE lists
    ADD COLUMN under_thing TEXT NULL
        CHECK (under_thing IS NULL OR starts_with(under_thing, split_part(kind, '.', 1) || '.'));

-- +goose Down
ALTER TABLE lists DROP COLUMN under_thing;

ALTER TABLE made_boards
    DROP CONSTRAINT made_boards_under_own_thing,
    DROP COLUMN under_thing,
    DROP COLUMN module,
    DROP COLUMN archived_at;
