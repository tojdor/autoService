BEGIN;

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL CHECK (email = btrim(email) AND email <> ''),
    password_hash TEXT NOT NULL CHECK (btrim(password_hash) <> ''),
    full_name TEXT NOT NULL CHECK (btrim(full_name) <> ''),
    phone TEXT NOT NULL CHECK (btrim(phone) <> ''),
    role TEXT NOT NULL CHECK (role IN ('CLIENT', 'SPECIALIST', 'MANAGER', 'ADMIN')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    must_change_password BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX users_email_lower_uidx ON users (lower(email));

CREATE TABLE clients (
    user_id UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE
);
CREATE TABLE specialists (
    user_id UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE
);
CREATE TABLE managers (
    user_id UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE
);
CREATE TABLE administrators (
    user_id UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE
);

COMMIT;
