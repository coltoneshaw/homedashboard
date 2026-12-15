-- A scheduled transaction can be split like any other. A line of one has
-- its scheduled transaction's id in parent_ref and takes its days, how
-- often and its account from it.

-- +goose Up
ALTER TABLE money_scheduled
    ADD COLUMN parent_ref TEXT NOT NULL DEFAULT '' CHECK (length(parent_ref) <= 100);

-- +goose Down
ALTER TABLE money_scheduled DROP COLUMN parent_ref;
