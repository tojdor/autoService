BEGIN;

CREATE TABLE status_history (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    entity TEXT NOT NULL CHECK (entity IN (
        'appointments','work_orders','works','spare_part_orders','consultations'
    )),
    entity_id UUID NOT NULL,
    old_status TEXT,
    new_status TEXT NOT NULL,
    actor_id UUID NOT NULL REFERENCES users (id),
    changed_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX status_history_entity_idx ON status_history (entity, entity_id, id);

CREATE TABLE audit_log (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_id UUID REFERENCES users (id),
    action TEXT NOT NULL CHECK (btrim(action) <> ''),
    target_type TEXT,
    target_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX audit_log_actor_idx ON audit_log (actor_id, id);

-- The repository sets the authenticated actor on the same transaction:
-- SELECT set_config('autoservice.actor_id', $1, true);
CREATE FUNCTION record_status_change() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    actor UUID := nullif(current_setting('autoservice.actor_id', true), '')::uuid;
    previous TEXT;
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF OLD.status IS NOT DISTINCT FROM NEW.status THEN
            RETURN NEW;
        END IF;
        previous := OLD.status;
    END IF;
    IF actor IS NULL THEN
        RAISE EXCEPTION 'Set autoservice.actor_id before writing a status'
            USING ERRCODE = '23502';
    END IF;
    INSERT INTO status_history (entity, entity_id, old_status, new_status, actor_id)
    VALUES (TG_TABLE_NAME, NEW.id, previous, NEW.status, actor);
    RETURN NEW;
END;
$$;

CREATE TRIGGER appointments_history AFTER INSERT OR UPDATE OF status ON appointments
    FOR EACH ROW EXECUTE FUNCTION record_status_change();
CREATE TRIGGER work_orders_history AFTER INSERT OR UPDATE OF status ON work_orders
    FOR EACH ROW EXECUTE FUNCTION record_status_change();
CREATE TRIGGER works_history AFTER INSERT OR UPDATE OF status ON works
    FOR EACH ROW EXECUTE FUNCTION record_status_change();
CREATE TRIGGER parts_history AFTER INSERT OR UPDATE OF status ON spare_part_orders
    FOR EACH ROW EXECUTE FUNCTION record_status_change();
CREATE TRIGGER consultations_history AFTER INSERT OR UPDATE OF status ON consultations
    FOR EACH ROW EXECUTE FUNCTION record_status_change();

COMMIT;
