-- Themes a parent made by copying a preset and changing its colors. A
-- preset's look is the design system's; a custom theme's is here, in the
-- same shape (web/src/shared/ds/theme/presets.ts): a page color, three
-- colors of ten shades each, an optional banner and a decoration. The key is
-- made from the id, so it is never a preset's key. The server holds every
-- row legible when it is written; the schema holds its shape, and keeps
-- control and invisible format characters (NUL, a newline, a bidi override)
-- out of the words.

-- +goose Up
CREATE TABLE theme_custom (
    id              BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    key             TEXT        GENERATED ALWAYS AS ('custom-' || id::text) STORED NOT NULL UNIQUE
                                CHECK (key ~ '^custom-[1-9][0-9]{0,18}$'),
    name            TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 40 AND name = btrim(name)
                                                AND name !~ '[[:cntrl:]\u00ad\u061c\u180e\u200b-\u200f\u202a-\u202e\u2060-\u2064\u2066-\u206f\ufeff]'),
    copied_from     TEXT        NOT NULL CHECK (copied_from ~ '^[a-z][a-z0-9-]{0,39}$'),
    ground          TEXT        NOT NULL CHECK (ground ~ '^#[0-9a-f]{6}$'),
    primary_shades  TEXT[]      NOT NULL CHECK (array_to_string(primary_shades, ',') ~ '^(#[0-9a-f]{6},){9}#[0-9a-f]{6}$'
                                                AND cardinality(primary_shades) = 10),
    accent_shades   TEXT[]      NOT NULL CHECK (array_to_string(accent_shades, ',') ~ '^(#[0-9a-f]{6},){9}#[0-9a-f]{6}$'
                                                AND cardinality(accent_shades) = 10),
    active_shades   TEXT[]      NOT NULL CHECK (array_to_string(active_shades, ',') ~ '^(#[0-9a-f]{6},){9}#[0-9a-f]{6}$'
                                                AND cardinality(active_shades) = 10),
    banner_shades   TEXT[]      NULL CHECK (array_to_string(banner_shades, ',') ~ '^(#[0-9a-f]{6},){9}#[0-9a-f]{6}$'
                                                AND cardinality(banner_shades) = 10),
    banner_greeting TEXT        NULL CHECK (length(banner_greeting) BETWEEN 1 AND 40
                                                AND banner_greeting = btrim(banner_greeting)
                                                AND banner_greeting !~ '[[:cntrl:]\u00ad\u061c\u180e\u200b-\u200f\u202a-\u202e\u2060-\u2064\u2066-\u206f\ufeff]'),
    decoration      TEXT        NOT NULL CHECK (decoration IN ('none', 'lights')),
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL,
    CHECK ((banner_shades IS NULL) = (banner_greeting IS NULL))
);

-- Two custom themes never share a name, whatever the case.
CREATE UNIQUE INDEX theme_custom_name_key ON theme_custom (lower(name));

-- +goose Down
DROP TABLE theme_custom;
