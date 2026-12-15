package service

import (
	"encoding/json"

	"autoservice/internal/model"
)

type RepairService struct{ *scope }

type OrderInput struct {
	Appointment string `json:"appointment_id"`
}

type WorkInput struct {
	Description string      `json:"description"`
	Price       json.Number `json:"price"`
}

type StatusInput struct {
	Status string `json:"status"`
}

type WorkChange struct {
	Status string  `json:"status"`
	Note   *string `json:"note"`
}

type PartRequest struct {
	Order    string `json:"work_order_id"`
	Part     string `json:"spare_part_id"`
	Quantity int    `json:"quantity"`
}

func (s *RepairService) Orders(car *string) ([]model.OrderDetail, error) {
	return s.repo.Repairs.Orders(s.user, car)
}

func (s *RepairService) Order(id string) (model.OrderDetail, error) {
	return s.repo.Repairs.Order(s.user, id)
}

func (s *RepairService) Works() ([]model.Work, error) { return s.repo.Repairs.Works(s.user.ID) }
func (s *RepairService) CreateOrder(v OrderInput) (model.Result, error) {
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	a, e := s.repo.Bookings.Appointment(s.user, v.Appointment)
	if e != nil {
		return model.Result{}, e
	}
	if a.Status != model.AppointmentConfirmed {
		return model.Result{}, conflict("Запись должна быть подтверждена")
	}
	return s.ensureOrder(a)
}

func (s *RepairService) editableOrder(id string) (model.OrderDetail, model.Appointment, error) {
	var a model.Appointment
	o, e := s.Order(id)
	if e != nil {
		return o, a, e
	}
	a, e = s.repo.Bookings.Appointment(s.user, o.AppointmentID)
	if e == nil && !has(a.Status, model.AppointmentConfirmed, model.AppointmentInProgress) {
		e = conflict("Запись недоступна для ремонта")
	}
	return o, a, e
}

func (s *RepairService) ChangeOrder(id string, v StatusInput) (model.Result, error) {
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	o, a, e := s.editableOrder(id)
	if e != nil {
		return model.Result{}, e
	}
	if s.user.Role == model.Specialist && !has(v.Status, "WAITING_PARTS", "IN_PROGRESS") {
		return model.Result{}, Denied
	}
	switch {
	case o.Status == model.WorkOrderInProgress && v.Status == "WAITING_PARTS", o.Status == model.WorkOrderWaitingParts && v.Status == "IN_PROGRESS":
	case o.Status == model.WorkOrderInProgress && v.Status == "READY":
		for _, w := range o.Works {
			if w.Status != model.WorkDone {
				return model.Result{}, conflict("Есть незавершённые работы")
			}
		}
		for _, p := range o.Parts {
			if has(p.Status, model.PartOrderRequested, model.PartOrderOrdered) {
				return model.Result{}, conflict("Есть незавершённые заказы запчастей")
			}
		}
	case o.Status == model.WorkOrderReady && v.Status == "CLOSED":
		if e = s.repo.Repairs.AppointmentStatus(a.ID, "DONE"); e != nil {
			return model.Result{}, e
		}
	default:
		return model.Result{}, conflict("Недопустимый переход состояния наряда")
	}
	return model.Result{OK: true}, s.repo.Repairs.OrderStatus(id, v.Status)
}

func (s *RepairService) AddWork(id string, v WorkInput) (model.Result, error) {
	if !pricePattern.MatchString(v.Price.String()) {
		return model.Result{}, invalid("Проверьте цену работы")
	}
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	o, a, e := s.editableOrder(id)
	if e != nil {
		return model.Result{}, e
	}
	if !has(o.Status, model.WorkOrderCreated, model.WorkOrderInProgress, model.WorkOrderWaitingParts) {
		return model.Result{}, conflict("Ремонт завершён")
	}
	return s.repo.Repairs.AddWork(o.ID, a.SpecialistID, v.Description, v.Price)
}

func (s *RepairService) ChangeWork(id string, v WorkChange) (model.Result, error) {
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	w, e := s.repo.Repairs.Work(id, s.user.ID)
	if e != nil {
		return model.Result{}, e
	}
	o, a, e := s.editableOrder(w.WorkOrderID)
	if e != nil {
		return model.Result{}, e
	}
	if !has(o.Status, model.WorkOrderCreated, model.WorkOrderInProgress) {
		return model.Result{}, conflict("Ремонт приостановлен или завершён")
	}
	if v.Status == "" && v.Note != nil {
		return s.repo.Repairs.WorkStatus(id, string(w.Status), v.Note)
	}
	if !(w.Status == model.WorkNotStarted && v.Status == "IN_PROGRESS" || w.Status == model.WorkInProgress && v.Status == "DONE") {
		return model.Result{}, conflict("Недопустимый переход состояния работы")
	}
	if o.Status == model.WorkOrderCreated {
		if e = s.repo.Repairs.AppointmentStatus(a.ID, "IN_PROGRESS"); e != nil {
			return model.Result{}, e
		}
		if e = s.repo.Repairs.OrderStatus(o.ID, "IN_PROGRESS"); e != nil {
			return model.Result{}, e
		}
	}
	return s.repo.Repairs.WorkStatus(id, v.Status, v.Note)
}

func (s *RepairService) RequestPart(v PartRequest) (model.Result, error) {
	if v.Quantity <= 0 {
		return model.Result{}, invalid("Количество должно быть положительным")
	}
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	o, _, e := s.editableOrder(v.Order)
	if e != nil {
		return model.Result{}, e
	}
	if !has(o.Status, model.WorkOrderInProgress, model.WorkOrderWaitingParts) {
		return model.Result{}, conflict("Запрос запчасти доступен во время ремонта")
	}
	return s.repo.Repairs.RequestPart(v.Order, v.Part, v.Quantity)
}

func (s *RepairService) ChangePart(id string, v StatusInput) (model.Result, error) {
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	p, e := s.repo.Repairs.PartOrder(id)
	if e != nil {
		return model.Result{}, e
	}
	if !(p.Status == model.PartOrderRequested && has(v.Status, "ORDERED", "CANCELLED") || p.Status == model.PartOrderOrdered && has(v.Status, "RECEIVED", "CANCELLED")) {
		return model.Result{}, conflict("Недопустимый переход состояния запчасти")
	}
	return s.repo.Repairs.PartStatus(id, v.Status)
}
