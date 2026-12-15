BEGIN;

CREATE TABLE work_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    appointment_id UUID NOT NULL UNIQUE REFERENCES appointments (id),
    status TEXT NOT NULL DEFAULT 'CREATED'
        CHECK (status IN ('CREATED','IN_PROGRESS','WAITING_PARTS','READY','CLOSED','CANCELLED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE works (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    work_order_id UUID NOT NULL REFERENCES work_orders (id),
    specialist_id UUID NOT NULL REFERENCES specialists (user_id),
    description TEXT NOT NULL CHECK (btrim(description) <> ''),
    note TEXT NOT NULL DEFAULT '',
    price NUMERIC(12,2) NOT NULL CHECK (price >= 0 AND price <> 'NaN'),
    status TEXT NOT NULL DEFAULT 'NOT_STARTED'
        CHECK (status IN ('NOT_STARTED','IN_PROGRESS','DONE')),
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    CHECK (
        (status = 'NOT_STARTED' AND started_at IS NULL AND finished_at IS NULL) OR
        (status = 'IN_PROGRESS' AND started_at IS NOT NULL AND finished_at IS NULL) OR
        (status = 'DONE' AND started_at IS NOT NULL AND finished_at IS NOT NULL
                         AND finished_at >= started_at)
    )
);
CREATE INDEX works_order_idx ON works (work_order_id);
CREATE INDEX works_specialist_idx ON works (specialist_id, status);

COMMIT;
