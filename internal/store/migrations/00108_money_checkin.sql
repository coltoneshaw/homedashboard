-- The monthly money check-in: a parent walks through the month just ended,
-- one step at a time (goals, budget, savings, waiting), and writes a note per
-- step for the next month. A check-in is one row per month (YYYY-MM, the
-- month looked back on); it is open until finished. A note is a parent's own
-- free text, one per step.

-- +goose Up
CREATE TABLE money_checkins (
    id          BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    month       TEXT        NOT NULL UNIQUE CHECK (month ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
    started_by_id  BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    started_at  TIMESTAMPTZ NOT NULL,
    finished_by_id BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    finished_at TIMESTAMPTZ NULL
);

CREATE TABLE money_checkin_notes (
    checkin_id  BIGINT      NOT NULL REFERENCES money_checkins (id) ON DELETE CASCADE,
    step        TEXT        NOT NULL CHECK (step IN ('goals', 'budget', 'savings', 'waiting')),
    body        TEXT        NOT NULL CHECK (length(body) BETWEEN 1 AND 2000),
    written_by_id  BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (checkin_id, step)
);

-- +goose Down
DROP TABLE money_checkin_notes;
DROP TABLE money_checkins;
