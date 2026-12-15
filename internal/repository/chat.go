package repository

import "autoservice/internal/model"

type CommunicationRepository struct{ *connection }

func (t *CommunicationRepository) Contacts(u model.User) ([]model.Contact, error) {
	return many[model.Contact](t.connection, `SELECT id,full_name,role FROM users v WHERE is_active AND (
 ($2='CLIENT' AND role IN ('SPECIALIST','MANAGER')) OR ($2='MANAGER' AND role IN ('CLIENT','SPECIALIST')) OR
 ($2='SPECIALIST' AND (role='MANAGER' OR (role='CLIENT' AND (EXISTS(SELECT FROM appointments WHERE client_id=v.id AND specialist_id=$1) OR EXISTS(SELECT FROM consultations WHERE client_id=v.id AND specialist_id=$1)))))) ORDER BY full_name`, u.ID, u.Role)
}

func (t *CommunicationRepository) Consultations(u model.User) ([]model.Consultation, error) {
	return many[model.Consultation](t.connection, "SELECT * FROM consultations WHERE $2='MANAGER' OR ($2='CLIENT' AND client_id=$1) OR ($2='SPECIALIST' AND specialist_id=$1) ORDER BY requested_at DESC", u.ID, u.Role)
}

func (t *CommunicationRepository) Consultation(id string) (model.Consultation, error) {
	return one[model.Consultation](t.connection, "SELECT * FROM consultations WHERE id=$1", id)
}

func (t *CommunicationRepository) RequestConsult(client, spec string) (model.Result, error) {
	return t.id("INSERT INTO consultations(client_id,specialist_id) SELECT $1,id FROM users WHERE id=$2 AND is_active AND role='SPECIALIST' RETURNING id", client, spec)
}

func (t *CommunicationRepository) BusyNow(id string) (bool, error) {
	return t.exists(`SELECT NOT EXISTS(SELECT FROM schedules WHERE specialist_id=$1 AND starts_at<=now() AND ends_at>now()) OR EXISTS(SELECT FROM consultations WHERE specialist_id=$1 AND status='OPEN') OR EXISTS(SELECT FROM appointments WHERE specialist_id=$1 AND status IN ('NEW','CONFIRMED','IN_PROGRESS') AND starts_at<=now() AND ends_at>now())`, id)
}

func (t *CommunicationRepository) ConsultStatus(id, status string) (model.Result, error) {
	return t.update(`UPDATE consultations SET status=$2,started_at=CASE WHEN $2='OPEN' THEN now() ELSE started_at END,finished_at=CASE WHEN $2='FINISHED' THEN now() ELSE finished_at END WHERE id=$1`, id, status)
}

func (t *CommunicationRepository) ClientOfSpecialist(client, spec string) (bool, error) {
	return t.exists(`SELECT EXISTS(SELECT FROM appointments WHERE client_id=$1 AND specialist_id=$2) OR EXISTS(SELECT FROM consultations WHERE client_id=$1 AND specialist_id=$2 AND status='OPEN')`, client, spec)
}

func (t *CommunicationRepository) Messages(id string) ([]model.Message, error) {
	return many[model.Message](t.connection, "SELECT * FROM messages WHERE sender_id=$1 OR receiver_id=$1 ORDER BY sent_at,id", id)
}

func (t *CommunicationRepository) Send(m model.Message) (model.Result, error) {
	return t.id("INSERT INTO messages(sender_id,receiver_id,appointment_id,work_order_id,consultation_id,body) VALUES($1,$2,$3,$4,$5,$6) RETURNING id", m.SenderID, m.ReceiverID, m.AppointmentID, m.WorkOrderID, m.ConsultationID, m.Body)
}

func (t *CommunicationRepository) ReadMessage(id, receiver string) (model.Result, error) {
	return t.update("UPDATE messages SET read_at=coalesce(read_at,now()) WHERE id=$1 AND receiver_id=$2", id, receiver)
}
