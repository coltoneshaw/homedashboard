-- Which theme the wall is drawn with. What a theme looks like is the design
-- system's (web/src/shared/ds/theme); the server only keeps when each one
-- runs by itself, and the one a parent is showing now. A run is a stretch of
-- every year, by month and day, and may cross the new year.

-- +goose Up
CREATE TABLE theme_runs (
    theme      TEXT        PRIMARY KEY CHECK (theme ~ '^[a-z][a-z0-9-]{0,39}$'),
    from_month SMALLINT    NOT NULL CHECK (from_month BETWEEN 1 AND 12),
    from_day   SMALLINT    NOT NULL CHECK (from_day BETWEEN 1 AND 31),
    to_month   SMALLINT    NOT NULL CHECK (to_month BETWEEN 1 AND 12),
    to_day     SMALLINT    NOT NULL CHECK (to_day BETWEEN 1 AND 31),
    updated_at TIMESTAMPTZ NOT NULL
);

-- At most one row: the theme a parent picked over the dates. No row means
-- the dates decide.
CREATE TABLE theme_shown (
    is_only    BOOLEAN     PRIMARY KEY DEFAULT TRUE CHECK (is_only),
    theme      TEXT        NOT NULL CHECK (theme ~ '^[a-z][a-z0-9-]{0,39}$'),
    updated_at TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE theme_shown;
DROP TABLE theme_runs;
