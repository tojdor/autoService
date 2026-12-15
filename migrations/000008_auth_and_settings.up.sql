BEGIN;
ALTER TABLE users ADD COLUMN token_version BIGINT NOT NULL DEFAULT 1;
CREATE TABLE service_settings (
    singleton BOOLEAN PRIMARY KEY DEFAULT true CHECK (singleton),
    shop_name TEXT NOT NULL CHECK (btrim(shop_name) <> '')
);
INSERT INTO service_settings (shop_name) VALUES ('Починим всё');
COMMIT;
