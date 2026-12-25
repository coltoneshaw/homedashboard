-- A weight is kept in tenths of the household's Weight unit (lb or kg), so the
-- columns no longer say lb. Only the names change; every value stays.

-- +goose Up
ALTER TABLE fitness_sets RENAME COLUMN tenth_lb TO tenths;
ALTER TABLE fitness_sets RENAME CONSTRAINT fitness_sets_tenth_lb_check TO fitness_sets_tenths_check;
ALTER TABLE fitness_regular_lifts RENAME COLUMN tenth_lb TO tenths;
ALTER TABLE fitness_regular_lifts RENAME CONSTRAINT fitness_regular_lifts_tenth_lb_check TO fitness_regular_lifts_tenths_check;
ALTER TABLE fitness_regular_lifts RENAME COLUMN step_tenth_lb TO step_tenths;
ALTER TABLE fitness_regular_lifts RENAME CONSTRAINT fitness_regular_lifts_step_tenth_lb_check TO fitness_regular_lifts_step_tenths_check;

-- +goose Down
ALTER TABLE fitness_regular_lifts RENAME CONSTRAINT fitness_regular_lifts_step_tenths_check TO fitness_regular_lifts_step_tenth_lb_check;
ALTER TABLE fitness_regular_lifts RENAME COLUMN step_tenths TO step_tenth_lb;
ALTER TABLE fitness_regular_lifts RENAME CONSTRAINT fitness_regular_lifts_tenths_check TO fitness_regular_lifts_tenth_lb_check;
ALTER TABLE fitness_regular_lifts RENAME COLUMN tenths TO tenth_lb;
ALTER TABLE fitness_sets RENAME CONSTRAINT fitness_sets_tenths_check TO fitness_sets_tenth_lb_check;
ALTER TABLE fitness_sets RENAME COLUMN tenths TO tenth_lb;
