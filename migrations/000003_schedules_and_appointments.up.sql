BEGIN;

-- UUID equality for the GiST exclusion constraints. May be shared with other schemas.
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    specialist_id UUID NOT NULL REFERENCES specialists (user_id),
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL CHECK (ends_at > starts_at),
    CONSTRAINT schedules_no_overlap EXCLUDE USING gist (
        specialist_id WITH =, tstzrange(starts_at, ends_at, '[)') WITH &&
    )
);

CREATE TABLE appointments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id UUID NOT NULL REFERENCES clients (user_id),
    car_id UUID NOT NULL,
    service_id UUID NOT NULL REFERENCES services (id),
    specialist_id UUID NOT NULL REFERENCES specialists (user_id),
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL CHECK (ends_at > starts_at),
    comment TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'NEW'
        CHECK (status IN ('NEW','CONFIRMED','IN_PROGRESS','DONE','CANCELLED','REJECTED')),
    rejection_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (car_id, client_id) REFERENCES cars (id, client_id),
    CHECK (status <> 'REJECTED' OR nullif(btrim(rejection_reason), '') IS NOT NULL),
    CONSTRAINT appointments_specialist_slot EXCLUDE USING gist (
        specialist_id WITH =, tstzrange(starts_at, ends_at, '[)') WITH &&
    ) WHERE (status IN ('NEW','CONFIRMED','IN_PROGRESS')),
    CONSTRAINT appointments_car_slot EXCLUDE USING gist (
        car_id WITH =, tstzrange(starts_at, ends_at, '[)') WITH &&
    ) WHERE (status IN ('NEW','CONFIRMED','IN_PROGRESS'))
);
CREATE INDEX appointments_client_time_idx ON appointments (client_id, starts_at);
CREATE INDEX appointments_specialist_time_idx ON appointments (specialist_id, starts_at);
CREATE INDEX appointments_car_time_idx ON appointments (car_id, starts_at);

COMMIT;
