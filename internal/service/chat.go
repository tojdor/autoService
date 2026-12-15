package service

import "autoservice/internal/model"

type CommunicationService struct{ *scope }

type ConsultationInput struct {
	Specialist string `json:"specialist_id"`
}

type Decision struct {
	Accept *bool `json:"accept"`
}

type MessageInput struct {
	Receiver     string  `json:"receiver_id"`
	Body         string  `json:"body"`
	Appointment  *string `json:"appointment_id"`
	Order        *string `json:"work_order_id"`
	Consultation *string `json:"consultation_id"`
}

func (s *CommunicationService) Contacts() ([]model.Contact, error) {
	return s.repo.Chat.Contacts(s.user)
}

func (s *CommunicationService) Consultations() ([]model.Consultation, error) {
	return s.repo.Chat.Consultations(s.user)
}

func (s *CommunicationService) RequestConsult(v ConsultationInput) (model.Result, error) {
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	return s.repo.Chat.RequestConsult(s.user.ID, v.Specialist)
}

func (s *CommunicationService) DecideConsult(id string, v Decision) (model.Result, error) {
	if v.Accept == nil {
		return model.Result{}, invalid("Укажите accept")
	}
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	c, e := s.repo.Chat.Consultation(id)
	if e != nil {
		return model.Result{}, e
	}
	if c.SpecialistID != s.user.ID {
		return model.Result{}, Denied
	}
	if c.Status != model.ConsultationRequested {
		return model.Result{}, conflict("Запрос уже обработан")
	}
	state := "REJECTED"
	if *v.Accept {
		busy, e := s.repo.Chat.BusyNow(s.user.ID)
		if e != nil {
			return model.Result{}, e
		}
		if busy {
			return model.Result{}, conflict("Специалист занят или сейчас вне смены")
		}
		state = "OPEN"
	}
	return s.repo.Chat.ConsultStatus(id, state)
}

func (s *CommunicationService) FinishConsult(id string) (model.Result, error) {
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	c, e := s.repo.Chat.Consultation(id)
	if e != nil {
		return model.Result{}, e
	}
	if !(s.user.Role == model.Specialist && s.user.ID == c.SpecialistID || s.user.Role == model.Client && s.user.ID == c.ClientID) {
		return model.Result{}, Denied
	}
	if c.Status != model.ConsultationOpen {
		return model.Result{}, conflict("Требуется активная консультация")
	}
	return s.repo.Chat.ConsultStatus(id, "FINISHED")
}

func (s *CommunicationService) Messages() ([]model.Message, error) {
	return s.repo.Chat.Messages(s.user.ID)
}

func (s *CommunicationService) ReadMessage(id string) (model.Result, error) {
	return s.repo.Chat.ReadMessage(id, s.user.ID)
}

func party(u model.User, a model.Appointment) bool {
	return u.Role == model.Manager || u.Role == model.Client && u.ID == a.ClientID || u.Role == model.Specialist && u.ID == a.SpecialistID
}

func (s *CommunicationService) Send(v MessageInput) (model.Result, error) {
	if !nonempty(v.Body) {
		return model.Result{}, invalid("Введите сообщение")
	}
	contexts := 0
	for _, p := range []*string{v.Consultation, v.Appointment, v.Order} {
		if p != nil {
			contexts++
		}
	}
	if contexts > 1 {
		return model.Result{}, invalid("Допустим один контекст сообщения")
	}
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	u, e := s.repo.Users.User(v.Receiver)
	if e != nil {
		return model.Result{}, e
	}
	if !u.IsActive || u.Role == model.Admin || u.Role == s.user.Role {
		return model.Result{}, Denied
	}
	switch {
	case v.Consultation != nil:
		c, e := s.repo.Chat.Consultation(*v.Consultation)
		if e != nil {
			return model.Result{}, e
		}
		if !(s.user.ID == c.ClientID && u.ID == c.SpecialistID || s.user.ID == c.SpecialistID && u.ID == c.ClientID) {
			return model.Result{}, Denied
		}
		if c.Status != model.ConsultationOpen {
			return model.Result{}, conflict("Консультация закрыта или ожидает решения")
		}
	case v.Order != nil || v.Appointment != nil:
		var aid string
		if v.Order != nil {
			o, e := s.repo.Repairs.Order(s.user, *v.Order)
			if e != nil {
				return model.Result{}, e
			}
			aid = o.AppointmentID
		} else {
			aid = *v.Appointment
		}
		a, e := s.repo.Bookings.Appointment(s.user, aid)
		if e != nil {
			return model.Result{}, e
		}
		if !party(s.user, a) || !party(u, a) {
			return model.Result{}, Denied
		}
	default:
		if !has(model.Client, s.user.Role, u.Role) {
			return model.Result{}, invalid("Для общения сотрудников укажите запись или наряд")
		}
		if has(model.Specialist, s.user.Role, u.Role) {
			client, spec := s.user.ID, u.ID
			if s.user.Role == model.Specialist {
				client, spec = spec, client
			}
			ok, e := s.repo.Chat.ClientOfSpecialist(client, spec)
			if e != nil {
				return model.Result{}, e
			}
			if !ok {
				return model.Result{}, Denied
			}
		}
	}
	return s.repo.Chat.Send(model.Message{SenderID: s.user.ID, ReceiverID: u.ID, Body: v.Body, ConsultationID: v.Consultation, AppointmentID: v.Appointment, WorkOrderID: v.Order})
}
