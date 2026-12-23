-- The notice that an outside system is not answering is for parents only
-- from now on. One already up when this runs was raised for everyone and would
-- stay in front of every reader until cleared, so make it the parents' own.
-- Where a parents row for the same type, subject and person is already up,
-- the everyone row is cleared instead, so the unique index never blocks this
-- and no row a kid can read is left up.

-- +goose Up
UPDATE notices e SET cleared_at = now()
WHERE e.type = 'admin.integration' AND e.audience = 'everyone' AND e.cleared_at IS NULL
  AND EXISTS (
    SELECT 1 FROM notices p
    WHERE p.type = e.type AND p.subject = e.subject
      AND COALESCE(p.person_id, 0) = COALESCE(e.person_id, 0)
      AND p.audience = 'parents' AND p.cleared_at IS NULL);

UPDATE notices SET audience = 'parents'
WHERE type = 'admin.integration' AND audience = 'everyone' AND cleared_at IS NULL;

-- +goose Down
-- A notice that was for parents only stays so: the older code reads the
-- column as it finds it, and nothing is lost by leaving it.
SELECT 1;
