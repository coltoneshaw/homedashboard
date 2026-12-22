-- +goose Up
-- Chores travel: a person (or the whole family) is away for a run of days.
-- Each job of the traveler's that the trip names is either excused for the
-- days or handed to a stand-in, who then ticks it and earns its stars.
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE chore_trips (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- NULL is everyone: the family mark.
    person_id     BIGINT      NULL REFERENCES people (id) ON DELETE CASCADE,
    title         TEXT        NOT NULL DEFAULT '' CHECK (char_length(title) <= 60),
    first_day     DATE        NOT NULL,
    last_day      DATE        NOT NULL,
    created_by_id BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL,
    CONSTRAINT chore_trips_days_check CHECK (last_day >= first_day AND last_day <= first_day + 60),
    -- One person is not away twice at once, and the family is not either.
    CONSTRAINT chore_trips_no_overlap EXCLUDE USING gist (
        COALESCE(person_id, 0) WITH =,
        daterange(first_day, last_day, '[]') WITH &&
    )
);
CREATE INDEX chore_trips_days_idx ON chore_trips (last_day, first_day);

CREATE TABLE chore_trip_jobs (
    trip_id     BIGINT NOT NULL REFERENCES chore_trips (id) ON DELETE CASCADE,
    job_id      BIGINT NOT NULL REFERENCES chore_jobs (id) ON DELETE CASCADE,
    -- NULL is excused: nobody does it.
    stand_in_id BIGINT NULL REFERENCES people (id) ON DELETE CASCADE,
    PRIMARY KEY (trip_id, job_id)
);
CREATE INDEX chore_trip_jobs_job_idx ON chore_trip_jobs (job_id);

-- +goose Down
DROP TABLE chore_trip_jobs;
DROP TABLE chore_trips;
-- The extension stays: other things may use it, and a role that may create
-- it may not be the one that rolls back.
