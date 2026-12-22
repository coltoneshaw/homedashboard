-- +goose Up
-- Chores: the jobs a parent sets up, and one tick per job per period that is
-- done. A job is archived rather than deleted, so its ticks and stars stay.
CREATE TABLE chore_jobs (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title       TEXT        NOT NULL CHECK (char_length(title) BETWEEN 1 AND 60),
    note        TEXT        NOT NULL DEFAULT '' CHECK (char_length(note) <= 120),
    cadence     TEXT        NOT NULL CHECK (cadence IN ('daily', 'weekly', 'monthly', 'once')),
    person_id   BIGINT      NULL REFERENCES people (id) ON DELETE RESTRICT,
    stars       INT         NOT NULL CHECK (stars BETWEEN 1 AND 10),
    day_part    SMALLINT    NOT NULL DEFAULT 1 CHECK (day_part BETWEEN 0 AND 2),
    due_weekday SMALLINT    NULL CHECK (due_weekday BETWEEN 1 AND 7),
    due_on      DATE        NULL,
    sort_order  INT         NOT NULL DEFAULT 0,
    archived_at TIMESTAMPTZ NULL,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    CONSTRAINT chore_jobs_weekday_cadence_check CHECK (due_weekday IS NULL OR cadence = 'weekly'),
    -- A one-off is a grab: done once, then gone. Its day is optional.
    CONSTRAINT chore_jobs_once_check CHECK (cadence <> 'once' OR person_id IS NULL),
    CONSTRAINT chore_jobs_due_on_cadence_check CHECK (due_on IS NULL OR cadence = 'once')
);
CREATE INDEX chore_jobs_person_idx ON chore_jobs (person_id, sort_order) WHERE archived_at IS NULL;

CREATE TABLE chore_ticks (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_id        BIGINT      NOT NULL REFERENCES chore_jobs (id) ON DELETE RESTRICT,
    period_start  DATE        NOT NULL,
    person_id     BIGINT      NOT NULL REFERENCES people (id) ON DELETE RESTRICT,
    ticked_by_id  BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    ticked_on     DATE        NOT NULL,
    star_entry_id BIGINT      NOT NULL UNIQUE REFERENCES star_ledger (id),
    created_at    TIMESTAMPTZ NOT NULL,
    CONSTRAINT chore_ticks_ticked_on_check CHECK (ticked_on >= period_start),
    CONSTRAINT chore_ticks_job_period_key UNIQUE (job_id, period_start)
);
CREATE INDEX chore_ticks_period_idx ON chore_ticks (period_start);
CREATE INDEX chore_ticks_person_period_idx ON chore_ticks (person_id, period_start);

-- +goose Down
DROP TABLE chore_ticks;
DROP TABLE chore_jobs;
