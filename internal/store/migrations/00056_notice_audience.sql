-- Who a notice is for. "everyone" is every reader, the bare wall included;
-- "parents" is a parent signed in and a service token with the admin scope.
-- The server never sends a reader a notice they may not see, so the audience
-- is in the key: a source raising the same type, subject and person for
-- everyone never touches the parents' row.

-- +goose Up
ALTER TABLE notices
    ADD COLUMN audience TEXT NOT NULL DEFAULT 'everyone' CHECK (audience IN ('everyone', 'parents'));

DROP INDEX notices_up_idx;
CREATE UNIQUE INDEX notices_up_idx ON notices (type, subject, COALESCE(person_id, 0), audience)
    WHERE cleared_at IS NULL;

-- +goose Down
-- A parents-only notice would become everyone's on the way down, and could
-- repeat an everyone row. Take every one that is up down first.
UPDATE notices SET cleared_at = now() WHERE audience = 'parents' AND cleared_at IS NULL;

DROP INDEX notices_up_idx;
CREATE UNIQUE INDEX notices_up_idx ON notices (type, subject, COALESCE(person_id, 0))
    WHERE cleared_at IS NULL;
ALTER TABLE notices DROP COLUMN audience;
