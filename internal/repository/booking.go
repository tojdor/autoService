package repository

import (
	"time"

	"autoservice/internal/model"
)

type BookingRepository struct{ *connection }

func (t *BookingRepository) Schedules(u model.User) ([]model.Schedule, error) {
	return many[model.Schedule](t.connection, "SELECT * FROM schedules WHERE $2='MANAGER' OR specialist_id=$1 ORDER BY starts_at", u.ID, u.Role)
}

func (t *BookingRepository) AddSchedule(id string, start, end time.Time) (model.Result, error) {
	return t.id("INSERT INTO schedules(specialist_id,starts_at,ends_at) SELECT id,$2,$3 FROM users WHERE id=$1 AND role='SPECIALIST' AND is_active RETURNING id", id, start, end)
}

func (t *BookingRepository) Schedule(id string) (model.Schedule, error) {
	return one[model.Schedule](t.connection, "SELECT * FROM schedules WHERE id=$1", id)
}

func (t *BookingRepository) ScheduleBusy(id string) (bool, error) {
	return t.exists(`SELECT EXISTS(SELECT FROM appointments a JOIN schedules s ON s.specialist_id=a.specialist_id WHERE s.id=$1 AND a.status IN ('NEW','CONFIRMED','IN_PROGRESS') AND tstzrange(a.starts_at,a.ends_at,'[)') && tstzrange(s.starts_at,s.ends_at,'[)'))`, id)
}

func (t *BookingRepository) DeleteSchedule(id string) (model.Result, error) {
	return t.update("DELETE FROM schedules WHERE id=$1", id)
}

func (t *BookingRepository) Slots(start, end time.Time, minutes int, specialist, ignore *string) ([]model.Slot, error) {
	return many[model.Slot](t.connection, `SELECT u.id AS specialist_id,u.full_name,slot AS starts_at,slot+d AS ends_at
 FROM schedules s JOIN users u ON u.id=s.specialist_id
 CROSS JOIN LATERAL (SELECT make_interval(mins=>$3) AS d) duration
 CROSS JOIN LATERAL generate_series(greatest(s.starts_at,$1::timestamptz),least(s.ends_at-d,$2::timestamptz),interval '15 minutes') slot
 WHERE u.is_active AND u.role='SPECIALIST' AND slot>now() AND ($4::uuid IS NULL OR u.id=$4)
 AND NOT EXISTS(SELECT FROM appointments a WHERE a.specialist_id=u.id AND a.status IN ('NEW','CONFIRMED','IN_PROGRESS') AND ($5::uuid IS NULL OR a.id<>$5) AND tstzrange(a.starts_at,a.ends_at,'[)') && tstzrange(slot,slot+d,'[)'))
 ORDER BY slot,u.id`, start, end, minutes, specialist, ignore)
}

func (t *BookingRepository) Appointments(u model.User) ([]model.Appointment, error) {
	return many[model.Appointment](t.connection, "SELECT a.* FROM appointments a WHERE "+appointmentScope+" ORDER BY starts_at DESC", u.ID, u.Role)
}

func (t *BookingRepository) Appointment(u model.User, id string) (model.Appointment, error) {
	return one[model.Appointment](t.connection, "SELECT a.* FROM appointments a WHERE "+appointmentScope+" AND a.id=$3", u.ID, u.Role, id)
}

func (t *BookingRepository) AddAppointment(a model.Appointment) (model.Result, error) {
	return t.id("INSERT INTO appointments(client_id,car_id,service_id,specialist_id,starts_at,ends_at,comment) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id", a.ClientID, a.CarID, a.ServiceID, a.SpecialistID, a.StartsAt, a.EndsAt, a.Comment)
}

func (t *BookingRepository) ChangeAppointment(a model.Appointment) error {
	return t.exec("UPDATE appointments SET specialist_id=$2,starts_at=$3,ends_at=$4,status=$5,comment=$6,rejection_reason=$7,updated_at=now() WHERE id=$1", a.ID, a.SpecialistID, a.StartsAt, a.EndsAt, a.Status, a.Comment, a.RejectionReason)
}

func (t *BookingRepository) AssignWorks(appointment, spec string) error {
	return t.exec("UPDATE works SET specialist_id=$2 WHERE work_order_id=(SELECT id FROM work_orders WHERE appointment_id=$1)", appointment, spec)
}

func (t *BookingRepository) CancelOrder(appointment string) error {
	return t.exec("UPDATE work_orders SET status='CANCELLED',updated_at=now() WHERE appointment_id=$1", appointment)
}

func (t *BookingRepository) History(id string) ([]model.History, error) {
	return many[model.History](t.connection, `WITH o AS (SELECT id FROM work_orders WHERE appointment_id=$1) SELECT h.* FROM status_history h WHERE
 (entity='appointments' AND entity_id=$1) OR (entity='work_orders' AND entity_id IN (SELECT id FROM o)) OR
 (entity='works' AND entity_id IN (SELECT id FROM works WHERE work_order_id IN (SELECT id FROM o))) OR
 (entity='spare_part_orders' AND entity_id IN (SELECT id FROM spare_part_orders WHERE work_order_id IN (SELECT id FROM o))) ORDER BY h.id`, id)
}

func (t *BookingRepository) Notifications(id string) ([]model.History, error) {
	return many[model.History](t.connection, `SELECT h.* FROM status_history h JOIN work_orders o ON h.entity='work_orders' AND h.entity_id=o.id JOIN appointments a ON a.id=o.appointment_id WHERE a.client_id=$1 ORDER BY h.id DESC`, id)
}

func (t *BookingRepository) ShiftWouldLoseBookings(id string, start, end time.Time) (bool, error) {
	return t.exists(`SELECT EXISTS(SELECT FROM schedules s JOIN appointments a ON a.specialist_id=s.specialist_id WHERE s.id=$1 AND a.status IN ('NEW','CONFIRMED','IN_PROGRESS') AND a.starts_at>=s.starts_at AND a.ends_at<=s.ends_at AND (a.starts_at<$2 OR a.ends_at>$3))`, id, start, end)
}

func (t *BookingRepository) ChangeSchedule(id string, start, end time.Time) (model.Result, error) {
	return t.update("UPDATE schedules SET starts_at=$2,ends_at=$3 WHERE id=$1", id, start, end)
}
