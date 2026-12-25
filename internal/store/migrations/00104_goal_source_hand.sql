-- +goose Up
-- A parent can keep logging by hand on a goal that follows another module,
-- when the offer says the module is the only place the number is kept. NULL
-- is the offer's own answer, so no row changes: the household holds no real
-- data yet, and a goal keeps reading its offer until a parent says beside.
ALTER TABLE goal_sources ADD COLUMN hand TEXT NULL
  CONSTRAINT goal_sources_hand_check CHECK (hand = 'beside');

-- +goose Down
-- A parent's choice is lost: every goal goes back to what its offer says.
ALTER TABLE goal_sources DROP COLUMN hand;
