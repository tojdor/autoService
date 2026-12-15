BEGIN;

CREATE TABLE spare_parts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    article TEXT NOT NULL CHECK (btrim(article) <> ''),
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    price NUMERIC(12,2) NOT NULL CHECK (price >= 0 AND price <> 'NaN'),
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);
CREATE UNIQUE INDEX spare_parts_article_uidx ON spare_parts (upper(btrim(article)));

CREATE TABLE spare_part_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    work_order_id UUID NOT NULL REFERENCES work_orders (id),
    spare_part_id UUID NOT NULL REFERENCES spare_parts (id),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(12,2) NOT NULL CHECK (unit_price >= 0 AND unit_price <> 'NaN'),
    status TEXT NOT NULL DEFAULT 'REQUESTED'
        CHECK (status IN ('REQUESTED','ORDERED','RECEIVED','CANCELLED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX spare_part_orders_work_order_idx ON spare_part_orders (work_order_id);

-- Aggregate each group separately: joining both detail tables would multiply rows.
CREATE VIEW work_order_totals AS
SELECT o.id AS work_order_id,
       coalesce((SELECT sum(w.price) FROM works w WHERE w.work_order_id = o.id), 0)
       + coalesce((SELECT sum(p.quantity * p.unit_price)
                   FROM spare_part_orders p
                   WHERE p.work_order_id = o.id AND p.status <> 'CANCELLED'), 0) AS total
FROM work_orders o;

COMMIT;
