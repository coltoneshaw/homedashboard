-- The notice that an outside system is not answering is for parents only
-- from now on. One already up when this runs was raised for everyone and would
-- stay in front of every reader until cleared, so make it the parents' own.
-- No parents row can exist yet: nothing raised one before this.

-- +goose Up
UPDATE notices SET audience = 'parents'
WHERE type = 'admin.integration' AND audience = 'everyone' AND cleared_at IS NULL;

-- +goose Down
-- A notice that was for parents only stays so: the older code reads the
-- column as it finds it, and nothing is lost by leaving it.
SELECT 1;
