-- Two things the budget app's way of sending only what changed needs. A
-- transaction says which other one it was matched with: an imported
-- transaction matched to one that was entered by hand is the same money
-- twice. And each kind of thing remembers when it was last read whole, so
-- it can be read whole again and made to match.

-- +goose Up
ALTER TABLE money_transactions
    ADD COLUMN matched_ref TEXT NOT NULL DEFAULT '' CHECK (length(matched_ref) <= 100);
ALTER TABLE money_reads
    ADD COLUMN filled_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE money_reads DROP COLUMN filled_at;
ALTER TABLE money_transactions DROP COLUMN matched_ref;
