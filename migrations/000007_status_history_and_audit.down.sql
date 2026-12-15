BEGIN;

DROP TRIGGER consultations_history ON consultations;
DROP TRIGGER parts_history ON spare_part_orders;
DROP TRIGGER works_history ON works;
DROP TRIGGER work_orders_history ON work_orders;
DROP TRIGGER appointments_history ON appointments;
DROP FUNCTION record_status_change();
DROP TABLE audit_log;
DROP TABLE status_history;

COMMIT;
