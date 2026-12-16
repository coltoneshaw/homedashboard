-- A board's grid: how many square cells go across the screen and how many
-- down. Both are set or neither is: a board with no grid shares the height
-- of the screen between its rows, as every board did before this.

-- +goose Up
ALTER TABLE boards
    ADD COLUMN grid_across SMALLINT CHECK (grid_across BETWEEN 4 AND 8),
    ADD COLUMN grid_down   SMALLINT CHECK (grid_down BETWEEN 2 AND 4),
    ADD CONSTRAINT boards_grid_whole CHECK ((grid_across IS NULL) = (grid_down IS NULL));

-- +goose Down
ALTER TABLE boards
    DROP CONSTRAINT boards_grid_whole,
    DROP COLUMN grid_down,
    DROP COLUMN grid_across;
