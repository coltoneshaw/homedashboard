-- +goose Up
-- Chores: a tick keeps the stars it earned, so chores reads its own table and
-- no longer joins the star ledger. The number is the earn entry's amount, which
-- never changes: an undo deletes the tick and writes its own entry.
ALTER TABLE chore_ticks ADD COLUMN stars INT NULL;
UPDATE chore_ticks t SET stars = l.amount FROM star_ledger l WHERE l.id = t.star_entry_id;
ALTER TABLE chore_ticks ALTER COLUMN stars SET NOT NULL;
ALTER TABLE chore_ticks ADD CONSTRAINT chore_ticks_stars_check CHECK (stars > 0);

-- +goose Down
ALTER TABLE chore_ticks DROP COLUMN stars;
