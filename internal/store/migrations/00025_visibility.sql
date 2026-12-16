-- Who may see a thing the dashboard keeps: a budget category, a savings pot,
-- a group of either. A thing is named by the id its module gives it. One with
-- no row here is seen by whoever its module says by default. The parents see
-- everything; a rule only ever says who else does.

-- +goose Up
CREATE TABLE visibility_rules (
    thing      TEXT        PRIMARY KEY CHECK (thing ~ '^[a-z0-9][a-zA-Z0-9._:-]{0,119}$'),
    -- everyone: the whole family. people: the parents and those named in
    -- visibility_people. parents: the parents alone.
    audience   TEXT        NOT NULL CHECK (audience IN ('everyone', 'people', 'parents')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE visibility_people (
    thing_key TEXT   NOT NULL REFERENCES visibility_rules (thing) ON DELETE CASCADE,
    person_id BIGINT NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    PRIMARY KEY (thing_key, person_id)
);

-- +goose Down
DROP TABLE visibility_people;
DROP TABLE visibility_rules;
