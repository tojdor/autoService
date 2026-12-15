package service

import (
	"errors"
	"time"

	"autoservice/internal/model"
	"autoservice/internal/repository"
)

type BookingService struct{ *scope }

type ShiftInput struct {
	Specialist string    `json:"specialist_id"`
	Start      time.Time `json:"starts_at"`
	End        time.Time `json:"ends_at"`
}

type BookingInput struct {
	Car        string    `json:"car_id"`
	Service    string    `json:"service_id"`
	Specialist *string   `json:"specialist_id"`
	Start      time.Time `json:"starts_at"`
	Comment    string    `json:"comment"`
}

type BookingChange struct {
	Action     string     `json:"action"`
	Start      *time.Time `json:"starts_at"`
	Specialist *string    `json:"specialist_id"`
	Comment    *string    `json:"comment"`
	Reason     *string    `json:"rejection_reason"`
}

func (s *BookingService) Schedules() ([]model.Schedule, error) {
	return s.repo.Bookings.Schedules(s.user)
}

func (s *BookingService) AddShift(v ShiftInput) (model.Result, error) {
	if !v.End.After(v.Start) || v.Start.IsZero() {
		return model.Result{}, invalid("Проверьте интервал смены")
	}
	if s.user.Role == model.Specialist {
		v.Specialist = s.user.ID
	}
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	return s.repo.Bookings.AddSchedule(v.Specialist, v.Start, v.End)
}

func (s *BookingService) RemoveShift(id string) (model.Result, error) {
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	shift, e := s.repo.Bookings.Schedule(id)
	if e != nil {
		return model.Result{}, e
	}
	if s.user.Role != model.Manager && shift.SpecialistID != s.user.ID {
		return model.Result{}, Denied
	}
	busy, e := s.repo.Bookings.ScheduleBusy(id)
	if e != nil {
		return model.Result{}, e
	}
	if busy {
		return model.Result{}, conflict("В смене есть активная запись")
	}
	return s.repo.Bookings.DeleteSchedule(id)
}

func (s *BookingService) Slots(service string, from time.Time, day bool) ([]model.Slot, error) {
	v, e := s.repo.Catalog.CatalogService(service)
	if e != nil {
		return nil, e
	}
	if !v.IsActive {
		return nil, conflict("Услуга архивирована")
	}
	to := from
	if day {
		to = from.Add(24*time.Hour - time.Microsecond)
	}
	return s.repo.Bookings.Slots(from, to, v.DurationMinutes, nil, nil)
}

func (s *BookingService) reserve(a *model.Appointment, pref, ignore *string) error {
	if !a.StartsAt.After(time.Now()) {
		return invalid("Выберите будущее время")
	}
	v, e := s.repo.Catalog.CatalogService(a.ServiceID)
	if e != nil {
		return e
	}
	if !v.IsActive {
		return conflict("Услуга архивирована")
	}
	slots, e := s.repo.Bookings.Slots(a.StartsAt, a.StartsAt, v.DurationMinutes, pref, ignore)
	if e != nil {
		return e
	}
	if len(slots) == 0 {
		return conflict("Интервал занят или вне смены")
	}
	a.SpecialistID = slots[0].SpecialistID
	a.EndsAt = slots[0].EndsAt
	return nil
}

func (s *BookingService) Book(v BookingInput) (model.Result, error) {
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	car, e := s.repo.Catalog.Car(v.Car)
	if e != nil {
		return model.Result{}, e
	}
	if s.user.Role == model.Client && car.ClientID != s.user.ID {
		return model.Result{}, repository.ErrNotFound
	}
	if s.user.Role == model.Manager {
		owner, e := s.repo.Users.User(car.ClientID)
		if e != nil {
			return model.Result{}, e
		}
		if !owner.IsActive || owner.Role != model.Client {
			return model.Result{}, conflict("У владельца машины нет действующей учётной записи клиента")
		}
	}
	if car.IsArchived {
		return model.Result{}, conflict("Автомобиль архивирован")
	}
	a := model.Appointment{CarID: v.Car, ClientID: car.ClientID, ServiceID: v.Service, StartsAt: v.Start, Comment: v.Comment}
	if e = s.reserve(&a, v.Specialist, nil); e != nil {
		return model.Result{}, e
	}
	return s.repo.Bookings.AddAppointment(a)
}

func (s *BookingService) Appointments() ([]model.Appointment, error) {
	return s.repo.Bookings.Appointments(s.user)
}

func (s *BookingService) Appointment(id string) (model.Appointment, error) {
	return s.repo.Bookings.Appointment(s.user, id)
}

func (s *BookingService) ChangeAppointment(id string, v BookingChange) (model.Result, error) {
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	a, e := s.Appointment(id)
	if e != nil {
		return model.Result{}, e
	}
	if !has(a.Status, model.AppointmentNew, model.AppointmentConfirmed) {
		return model.Result{}, conflict("Изменение записи уже недоступно")
	}
	if v.Comment != nil {
		a.Comment = *v.Comment
	}
	switch v.Action {
	case "cancel", "reject":
		if v.Action == "reject" {
			if s.user.Role != model.Manager {
				return model.Result{}, Denied
			}
			if v.Reason == nil || !nonempty(*v.Reason) {
				return model.Result{}, invalid("Укажите причину отказа")
			}
			a.Status = model.AppointmentRejected
			a.RejectionReason = v.Reason
		} else {
			a.Status = model.AppointmentCancelled
		}
		if e = s.repo.Bookings.CancelOrder(id); e != nil {
			return model.Result{}, e
		}
	case "confirm", "reschedule":
		if v.Action == "confirm" && s.user.Role != model.Manager {
			return model.Result{}, Denied
		}
		if v.Start != nil {
			a.StartsAt = *v.Start
		}
		pref := v.Specialist
		if pref == nil {
			pref = &a.SpecialistID
		}
		if e = s.reserve(&a, pref, &id); e != nil {
			return model.Result{}, e
		}
		if v.Action == "confirm" {
			a.Status = model.AppointmentConfirmed
		} else if s.user.Role == model.Client {
			a.Status = model.AppointmentNew
		}
		if e = s.repo.Bookings.AssignWorks(id, a.SpecialistID); e != nil {
			return model.Result{}, e
		}
	default:
		return model.Result{}, invalid("Неизвестное действие")
	}
	if e = s.repo.Bookings.ChangeAppointment(a); e != nil {
		return model.Result{}, e
	}
	if v.Action == "confirm" {
		return s.ensureOrder(a)
	}
	return model.Result{OK: true}, nil
}

func (s *scope) ensureOrder(a model.Appointment) (model.Result, error) {
	r, e := s.repo.Repairs.OrderID(a.ID)
	if !errors.Is(e, repository.ErrNotFound) {
		return r, e
	}
	v, e := s.repo.Catalog.CatalogService(a.ServiceID)
	if e != nil {
		return model.Result{}, e
	}
	r, e = s.repo.Repairs.AddOrder(a.ID)
	if e != nil {
		return r, e
	}
	_, e = s.repo.Repairs.AddWork(r.ID, a.SpecialistID, v.Name, v.Price)
	return r, e
}

func (s *BookingService) History(id string) ([]model.History, error) {
	if _, e := s.Appointment(id); e != nil {
		return nil, e
	}
	return s.repo.Bookings.History(id)
}

func (s *BookingService) Notifications() ([]model.History, error) {
	return s.repo.Bookings.Notifications(s.user.ID)
}

type ShiftTimes struct {
	Start time.Time `json:"starts_at"`
	End   time.Time `json:"ends_at"`
}

func (s *BookingService) ChangeShift(id string, v ShiftTimes) (model.Result, error) {
	if v.Start.IsZero() || !v.End.After(v.Start) {
		return model.Result{}, invalid("Проверьте интервал смены")
	}
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	shift, e := s.repo.Bookings.Schedule(id)
	if e != nil {
		return model.Result{}, e
	}
	if s.user.Role == model.Specialist && shift.SpecialistID != s.user.ID {
		return model.Result{}, Denied
	}
	busy, e := s.repo.Bookings.ShiftWouldLoseBookings(id, v.Start, v.End)
	if e != nil {
		return model.Result{}, e
	}
	if busy {
		return model.Result{}, conflict("Новый интервал не включает активные записи")
	}
	return s.repo.Bookings.ChangeSchedule(id, v.Start, v.End)
}
