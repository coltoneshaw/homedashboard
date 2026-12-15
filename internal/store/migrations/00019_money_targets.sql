-- More of what the budget app knows about a category in a month: what is
-- left in it, and the target it is saving towards, if it has one. Amounts
-- are whole milliunits and, like the others here, never sent to a screen.

-- +goose Up
ALTER TABLE money_categories
    ADD COLUMN balance_milli     BIGINT NOT NULL DEFAULT 0,
    -- The budget app's word for the kind of target: 'TB', 'TBD', 'MF', 'NEED', 'DEBT'. '' for none.
    ADD COLUMN goal_type         TEXT   NOT NULL DEFAULT '' CHECK (length(goal_type) <= 20),
    ADD COLUMN goal_target_milli BIGINT NOT NULL DEFAULT 0,
    -- How far along the target is, as the budget app works it out.
    ADD COLUMN goal_percent      INT    NOT NULL DEFAULT 0 CHECK (goal_percent BETWEEN 0 AND 100);

-- +goose Down
ALTER TABLE money_categories
    DROP COLUMN balance_milli,
    DROP COLUMN goal_type,
    DROP COLUMN goal_target_milli,
    DROP COLUMN goal_percent;
