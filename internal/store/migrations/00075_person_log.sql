-- +goose Up
-- A person's log: what happened for them, newest first (ids rise with time), written by the
-- platform when a write that names them succeeds and when a notice about
-- them goes up. Each row goes with its person. Who did it outlives them as
-- nobody. thing is the visibility thing the entry is about, asked with the
-- same rule as the thing itself before a reader is sent the entry.
CREATE TABLE person_log_entries (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    person_id   BIGINT      NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    happened_at TIMESTAMPTZ NOT NULL,
    module      TEXT        NOT NULL CHECK (module ~ '^[a-z][a-z0-9]{0,39}$'),
    kind        TEXT        NOT NULL CHECK (kind ~ '^[a-z][a-zA-Z]{0,39}$'),
    title       TEXT        NOT NULL CHECK (length(title) BETWEEN 1 AND 200),
    actor_id    BIGINT      NULL REFERENCES people (id) ON DELETE SET NULL,
    audience    TEXT        NOT NULL CHECK (audience IN ('everyone', 'parents', 'person')),
    thing       TEXT        NULL CHECK (thing ~ '^[a-z0-9][a-zA-Z0-9._:-]{0,119}$'),
    link_module TEXT        NULL CHECK (link_module ~ '^[a-z][a-z0-9]{0,39}$'),
    link_key    TEXT        NULL CHECK (length(link_key) BETWEEN 1 AND 120),
    created_at  TIMESTAMPTZ NOT NULL,
    CHECK ((link_module IS NULL) = (link_key IS NULL))
);
CREATE INDEX person_log_entries_person_idx ON person_log_entries (person_id, id DESC);
CREATE INDEX person_log_entries_at_idx ON person_log_entries (happened_at, id);

-- When each person last looked at their own log: entries after it are new
-- to them. Only the person moves it.
CREATE TABLE person_log_seens (
    person_id BIGINT      PRIMARY KEY REFERENCES people (id) ON DELETE CASCADE,
    seen_at   TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE person_log_seens;
DROP TABLE person_log_entries;
