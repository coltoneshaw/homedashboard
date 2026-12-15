-- Modules a parent has switched off. A module with no row is on, so a module
-- added to the code later starts on without a migration.

-- +goose Up
CREATE TABLE module_switches (
    module_id  TEXT        PRIMARY KEY CHECK (module_id ~ '^[a-z][a-z0-9]{0,29}$'),
    enabled    BOOLEAN     NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE module_switches;
