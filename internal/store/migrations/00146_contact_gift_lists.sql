-- +goose Up
-- A contact's gift ideas are a platform list held under the contact
-- (contacts.<id>), made on the first idea. The contacts module removes the
-- list when it removes the contact, so the link never dangles.
ALTER TABLE contacts
    ADD COLUMN gift_list_id BIGINT NULL UNIQUE REFERENCES lists(id);

-- +goose Down
ALTER TABLE contacts DROP COLUMN gift_list_id;
