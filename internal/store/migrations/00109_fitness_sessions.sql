-- +goose Up
-- A live lift: what a parent started and fills in set by set. One open
-- session for each person; finishing it makes a workout and drops it.
CREATE TABLE fitness_sessions (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    person_id  BIGINT NOT NULL UNIQUE REFERENCES people(id) ON DELETE CASCADE,
    regular_id BIGINT NULL REFERENCES fitness_regulars(id) ON DELETE SET NULL,
    title      TEXT NOT NULL CHECK (length(title) <= 60),
    started_at TIMESTAMPTZ NOT NULL,
    touched_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX fitness_sessions_regular_idx ON fitness_sessions (regular_id);

-- set_no counts the session's sets from 1 across every exercise.
CREATE TABLE fitness_session_sets (
    session_id BIGINT NOT NULL REFERENCES fitness_sessions(id) ON DELETE CASCADE,
    set_no     INT NOT NULL CHECK (set_no BETWEEN 1 AND 400),
    lift_order INT NOT NULL CHECK (lift_order BETWEEN 1 AND 20),
    lift       TEXT NOT NULL CHECK (length(lift) BETWEEN 1 AND 40),
    reps       INT NULL CHECK (reps BETWEEN 1 AND 100),
    seconds    INT NULL CHECK (seconds BETWEEN 1 AND 3600),
    tenths     INT NOT NULL CHECK (tenths BETWEEN 0 AND 30000),
    done       BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (session_id, set_no),
    CHECK ((reps IS NULL) <> (seconds IS NULL))
);

-- +goose Down
DROP TABLE fitness_session_sets;
DROP TABLE fitness_sessions;
