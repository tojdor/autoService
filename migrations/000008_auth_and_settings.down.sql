BEGIN;
DROP TABLE service_settings;
ALTER TABLE users DROP COLUMN token_version;
COMMIT;
