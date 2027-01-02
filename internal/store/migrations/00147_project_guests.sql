-- +goose Up
-- A project's guests: the contacts coming to it. A guest is only coming:
-- no row, no task, never one of the household. Projects never reads
-- People's tables: it asks People which of its guests the reader may see
-- (home.ContactSeer). The foreign key to contacts is only there so
-- removing a contact removes its links. A project keeps at most 40, which
-- the handler holds.
CREATE TABLE project_guests (
    project_id BIGINT      NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    contact_id BIGINT      NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
    added_at   TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (project_id, contact_id)
);

CREATE INDEX project_guests_contact_idx ON project_guests (contact_id);

-- +goose Down
DROP TABLE project_guests;
