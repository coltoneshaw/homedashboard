-- +goose Up
-- The example module's plants, who looks after each and the days each was
-- watered on, as rows: the reference module shows that state another copy of
-- the server must agree on lives in Postgres, not in memory. Waterings carry
-- no foreign key: the days outlive the module's switch, as a real module's
-- rows do.
CREATE TABLE example_plants (
    name       TEXT PRIMARY KEY CHECK (char_length(name) BETWEEN 1 AND 40),
    watered_at TIMESTAMPTZ NOT NULL,
    owner_id   BIGINT NULL REFERENCES people (id) ON DELETE SET NULL
);

CREATE TABLE example_waterings (
    plant TEXT NOT NULL CHECK (char_length(plant) BETWEEN 1 AND 40),
    day   DATE NOT NULL,
    PRIMARY KEY (plant, day)
);

-- +goose Down
DROP TABLE example_waterings;
DROP TABLE example_plants;
