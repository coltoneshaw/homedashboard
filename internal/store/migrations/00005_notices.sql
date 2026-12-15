-- Notices: what the dashboard is telling the family. A standing notice is a
-- count that stays until it is dealt with (2 to buy). An event is a moment
-- (the doorbell). Each has a level, and may belong to one person. Whoever
-- raised one names it by type and subject, and raising it again while it is
-- still up changes it in place, so a source never has to remember an id.

-- +goose Up
CREATE TABLE notices (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- "module.name": the module before the dot owns it.
    type       TEXT        NOT NULL CHECK (type ~ '^[a-z][a-z0-9]{0,29}\.[a-z][a-zA-Z0-9]{0,39}$'),
    -- Which thing of that type: "front-door", "2026-12-14". Empty when a
    -- type only ever has one.
    subject    TEXT        NOT NULL DEFAULT '' CHECK (length(subject) <= 120),
    kind       TEXT        NOT NULL CHECK (kind IN ('standing', 'event')),
    level      TEXT        NOT NULL CHECK (level IN ('attention', 'urgent')),
    person_id  BIGINT      NULL REFERENCES people (id) ON DELETE CASCADE,
    title      TEXT        NOT NULL CHECK (length(title) BETWEEN 1 AND 120),
    detail     TEXT        NOT NULL DEFAULT '' CHECK (length(detail) <= 300),
    -- How many things it stands for: 2 to buy.
    count      INT         NOT NULL DEFAULT 1 CHECK (count BETWEEN 1 AND 999),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    -- After this it is no longer shown, cleared or not.
    expires_at TIMESTAMPTZ NULL,
    cleared_at TIMESTAMPTZ NULL,
    CHECK (expires_at IS NULL OR expires_at > created_at)
);

-- One notice up at a time for a type, a subject and a person.
CREATE UNIQUE INDEX notices_up_idx ON notices (type, subject, COALESCE(person_id, 0))
    WHERE cleared_at IS NULL;

-- +goose Down
DROP TABLE notices;
