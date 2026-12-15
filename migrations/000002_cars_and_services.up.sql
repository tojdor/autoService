BEGIN;

CREATE TABLE cars (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id UUID NOT NULL REFERENCES clients (user_id),
    brand TEXT NOT NULL CHECK (btrim(brand) <> ''),
    model TEXT NOT NULL CHECK (btrim(model) <> ''),
    production_year INTEGER NOT NULL CHECK (production_year BETWEEN 1886 AND 2100),
    vin TEXT NOT NULL UNIQUE CHECK (vin ~ '^[A-HJ-NPR-Z0-9]{17}$'),
    plate TEXT NOT NULL CHECK (plate = btrim(plate) AND plate <> ''),
    is_archived BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (id, client_id)
);

CREATE INDEX cars_client_idx ON cars (client_id);
CREATE UNIQUE INDEX cars_plate_uidx ON cars (upper(replace(plate, ' ', '')));

CREATE TABLE services (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    description TEXT NOT NULL DEFAULT '',
    price NUMERIC(12,2) NOT NULL CHECK (price >= 0 AND price <> 'NaN'),
    duration_minutes INTEGER NOT NULL CHECK (duration_minutes > 0),
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);
CREATE UNIQUE INDEX services_name_uidx ON services (lower(btrim(name)));
CREATE INDEX services_search_idx ON services
    USING gin (to_tsvector('russian', name || ' ' || description));

COMMIT;
