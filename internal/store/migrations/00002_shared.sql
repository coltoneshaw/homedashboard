-- What every feature shares: the three pillars goals hang from, and the star
-- bank with its ledger.

-- +goose Up
CREATE TABLE pillars (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    key         TEXT NOT NULL UNIQUE CHECK (key ~ '^[a-z_]{1,30}$'),
    name        TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 30),
    long_name   TEXT NOT NULL CHECK (length(long_name) BETWEEN 1 AND 60),
    description TEXT NOT NULL DEFAULT '' CHECK (length(description) BETWEEN 0 AND 300),
    sort_order  INT  NOT NULL DEFAULT 0
);

INSERT INTO pillars (key, name, long_name, description, sort_order) VALUES
    ('financial', 'Financial', 'Financial health',
     'Build security, reduce debt, grow savings, protect our family, and spend in line with our values.', 1),
    ('physical', 'Physical', 'Physical health',
     'Move regularly, eat well, recover, and make outdoor activity part of family life.', 2),
    ('relational', 'Relational', 'Relational health',
     'Be present, strengthen our marriage, raise confident and independent children, and share experiences.', 3);

CREATE TABLE star_rules (
    id                    SMALLINT    PRIMARY KEY CHECK (id = 1),
    stars_per_weekly_job  INT         NOT NULL DEFAULT 1 CHECK (stars_per_weekly_job BETWEEN 1 AND 10),
    stars_per_monthly_job INT         NOT NULL DEFAULT 3 CHECK (stars_per_monthly_job BETWEEN 1 AND 20),
    spin_cost             INT         NOT NULL DEFAULT 20 CHECK (spin_cost BETWEEN 5 AND 200 AND spin_cost % 5 = 0),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO star_rules (id) VALUES (1);

-- The CHECK is the invariant: the bank is never negative.
CREATE TABLE star_bank (
    id      SMALLINT PRIMARY KEY CHECK (id = 1),
    balance INT      NOT NULL DEFAULT 0 CHECK (balance >= 0)
);

INSERT INTO star_bank (id) VALUES (1);

CREATE TABLE star_ledger (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind        TEXT        NOT NULL CHECK (kind IN ('earn', 'undo', 'spend', 'spin', 'refund', 'adjust')),
    amount      INT         NOT NULL CHECK (amount <> 0),
    person_id   BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    source      TEXT        NOT NULL DEFAULT '' CHECK (length(source) BETWEEN 0 AND 20),
    source_ref  TEXT        NOT NULL DEFAULT '' CHECK (length(source_ref) BETWEEN 0 AND 60),
    note        TEXT        NOT NULL DEFAULT '' CHECK (length(note) BETWEEN 0 AND 200),
    reverses_id BIGINT      NULL UNIQUE REFERENCES star_ledger (id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (
        (kind IN ('earn', 'refund') AND amount > 0)
        OR (kind IN ('undo', 'spend', 'spin') AND amount < 0)
        OR kind = 'adjust'
    )
);

CREATE INDEX star_ledger_created_idx ON star_ledger (created_at DESC);
CREATE INDEX star_ledger_kind_created_idx ON star_ledger (kind, created_at DESC);

-- +goose Down
DROP TABLE star_ledger;
DROP TABLE star_bank;
DROP TABLE star_rules;
DROP TABLE pillars;
