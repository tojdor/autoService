package repository

import (
	"encoding/json"

	"autoservice/internal/model"
)

const orderView = `SELECT o.*,a.car_id,a.client_id,u.full_name AS specialist_name,t.total,
 coalesce((SELECT jsonb_agg(to_jsonb(w) ORDER BY w.id) FROM works w WHERE w.work_order_id=o.id),'[]') AS works,
 coalesce((SELECT jsonb_agg(to_jsonb(p)||jsonb_build_object('name',s.name,'article',s.article) ORDER BY p.id) FROM spare_part_orders p JOIN spare_parts s ON s.id=p.spare_part_id WHERE p.work_order_id=o.id),'[]') AS parts
 FROM work_orders o JOIN appointments a ON a.id=o.appointment_id JOIN users u ON u.id=a.specialist_id JOIN work_order_totals t ON t.work_order_id=o.id WHERE ` + appointmentScope

type RepairRepository struct{ *connection }

func (t *RepairRepository) Orders(u model.User, car *string) ([]model.OrderDetail, error) {
	return many[model.OrderDetail](t.connection, orderView+" AND ($3::uuid IS NULL OR a.car_id=$3) ORDER BY o.created_at DESC", u.ID, u.Role, car)
}

func (t *RepairRepository) Order(u model.User, id string) (model.OrderDetail, error) {
	return one[model.OrderDetail](t.connection, orderView+" AND o.id=$3", u.ID, u.Role, id)
}

func (t *RepairRepository) OrderID(appointment string) (model.Result, error) {
	return t.id("SELECT id FROM work_orders WHERE appointment_id=$1", appointment)
}

func (t *RepairRepository) AddOrder(appointment string) (model.Result, error) {
	return t.id("INSERT INTO work_orders(appointment_id) VALUES($1) RETURNING id", appointment)
}

func (t *RepairRepository) OrderStatus(id, status string) error {
	return t.exec("UPDATE work_orders SET status=$2,updated_at=now() WHERE id=$1", id, status)
}

func (t *RepairRepository) AppointmentStatus(id, status string) error {
	return t.exec("UPDATE appointments SET status=$2,updated_at=now() WHERE id=$1", id, status)
}

func (t *RepairRepository) AddWork(order, spec, description string, price json.Number) (model.Result, error) {
	return t.id("INSERT INTO works(work_order_id,specialist_id,description,price) VALUES($1,$2,$3,$4) RETURNING id", order, spec, description, price.String())
}

func (t *RepairRepository) Works(id string) ([]model.Work, error) {
	return many[model.Work](t.connection, "SELECT * FROM works WHERE specialist_id=$1 ORDER BY id", id)
}

func (t *RepairRepository) Work(id, spec string) (model.Work, error) {
	return one[model.Work](t.connection, "SELECT * FROM works WHERE id=$1 AND specialist_id=$2", id, spec)
}

func (t *RepairRepository) WorkStatus(id, status string, note *string) (model.Result, error) {
	return t.update(`UPDATE works SET status=$2,note=coalesce($3,note),started_at=CASE WHEN $2 IN ('IN_PROGRESS','DONE') THEN coalesce(started_at,now()) ELSE started_at END,finished_at=CASE WHEN $2='DONE' THEN coalesce(finished_at,now()) ELSE finished_at END WHERE id=$1`, id, status, note)
}

func (t *RepairRepository) RequestPart(order, part string, qty int) (model.Result, error) {
	return t.id("INSERT INTO spare_part_orders(work_order_id,spare_part_id,quantity,unit_price) SELECT $1,id,$3,price FROM spare_parts WHERE id=$2 AND is_active RETURNING id", order, part, qty)
}

func (t *RepairRepository) PartOrder(id string) (model.PartOrder, error) {
	return one[model.PartOrder](t.connection, "SELECT * FROM spare_part_orders WHERE id=$1", id)
}

func (t *RepairRepository) PartStatus(id, status string) (model.Result, error) {
	return t.update("UPDATE spare_part_orders SET status=$2,updated_at=now() WHERE id=$1", id, status)
}
