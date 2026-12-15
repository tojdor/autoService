BEGIN;

DROP TABLE appointments;
DROP TABLE schedules;
-- btree_gist can also belong to another application; keep the extension.

COMMIT;
