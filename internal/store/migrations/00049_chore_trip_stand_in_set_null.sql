-- +goose Up
-- A stand-in who is deleted leaves the job excused (NULL), as the column
-- says; the row must not go with them, or the traveler's job falls due
-- while they are away.
ALTER TABLE chore_trip_jobs DROP CONSTRAINT chore_trip_jobs_stand_in_id_fkey;
ALTER TABLE chore_trip_jobs ADD CONSTRAINT chore_trip_jobs_stand_in_id_fkey
    FOREIGN KEY (stand_in_id) REFERENCES people (id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE chore_trip_jobs DROP CONSTRAINT chore_trip_jobs_stand_in_id_fkey;
ALTER TABLE chore_trip_jobs ADD CONSTRAINT chore_trip_jobs_stand_in_id_fkey
    FOREIGN KEY (stand_in_id) REFERENCES people (id) ON DELETE CASCADE;
