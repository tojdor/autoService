BEGIN;

CREATE TABLE consultations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id UUID NOT NULL REFERENCES clients (user_id),
    specialist_id UUID NOT NULL REFERENCES specialists (user_id),
    status TEXT NOT NULL DEFAULT 'REQUESTED'
        CHECK (status IN ('REQUESTED','OPEN','REJECTED','FINISHED')),
    requested_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    CHECK (
        (status IN ('REQUESTED','REJECTED') AND started_at IS NULL AND finished_at IS NULL) OR
        (status = 'OPEN' AND started_at IS NOT NULL AND finished_at IS NULL) OR
        (status = 'FINISHED' AND started_at IS NOT NULL AND finished_at IS NOT NULL
                             AND finished_at >= started_at)
    )
);
CREATE INDEX consultations_client_idx ON consultations (client_id, requested_at);
CREATE INDEX consultations_specialist_idx ON consultations (specialist_id, requested_at);
CREATE UNIQUE INDEX consultations_one_open_per_specialist ON consultations (specialist_id)
    WHERE status = 'OPEN';

CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sender_id UUID NOT NULL REFERENCES users (id),
    receiver_id UUID NOT NULL REFERENCES users (id),
    appointment_id UUID REFERENCES appointments (id),
    work_order_id UUID REFERENCES work_orders (id),
    consultation_id UUID REFERENCES consultations (id),
    body TEXT NOT NULL CHECK (length(btrim(body)) BETWEEN 1 AND 4000),
    sent_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    read_at TIMESTAMPTZ,
    CHECK (sender_id <> receiver_id),
    CHECK (num_nonnulls(appointment_id, work_order_id, consultation_id) <= 1),
    CHECK (read_at IS NULL OR read_at >= sent_at)
);
CREATE INDEX messages_inbox_idx ON messages (receiver_id, sent_at);
CREATE INDEX messages_outbox_idx ON messages (sender_id, sent_at);
CREATE INDEX messages_consultation_idx ON messages (consultation_id, sent_at)
    WHERE consultation_id IS NOT NULL;

COMMIT;
