-- +goose Up
-- American spelling: the sign-in code table and everything named after it.
ALTER TABLE device_enrol_codes RENAME TO device_enroll_codes;
ALTER INDEX device_enrol_codes_device_idx RENAME TO device_enroll_codes_device_idx;
ALTER INDEX device_enrol_codes_pkey RENAME TO device_enroll_codes_pkey;
ALTER TABLE device_enroll_codes RENAME CONSTRAINT device_enrol_codes_code_hash_key TO device_enroll_codes_code_hash_key;
ALTER TABLE device_enroll_codes RENAME CONSTRAINT device_enrol_codes_device_id_fkey TO device_enroll_codes_device_id_fkey;
ALTER SEQUENCE device_enrol_codes_id_seq RENAME TO device_enroll_codes_id_seq;

-- +goose Down
ALTER SEQUENCE device_enroll_codes_id_seq RENAME TO device_enrol_codes_id_seq;
ALTER TABLE device_enroll_codes RENAME CONSTRAINT device_enroll_codes_device_id_fkey TO device_enrol_codes_device_id_fkey;
ALTER TABLE device_enroll_codes RENAME CONSTRAINT device_enroll_codes_code_hash_key TO device_enrol_codes_code_hash_key;
ALTER INDEX device_enroll_codes_pkey RENAME TO device_enrol_codes_pkey;
ALTER INDEX device_enroll_codes_device_idx RENAME TO device_enrol_codes_device_idx;
ALTER TABLE device_enroll_codes RENAME TO device_enrol_codes;
