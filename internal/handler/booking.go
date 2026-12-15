package handler

import (
	"autoservice/internal/model"
	"autoservice/internal/service"
)

func (a api) booking() {
	all := service.All
	book := service.Only(model.Client, model.Manager)
	staff := service.Only(model.Manager, model.Specialist)
	a.route("GET", "/specialist/schedule", staff, read((*service.Session).Schedules))
	a.route("POST", "/specialist/schedule", staff, body((*service.Session).AddShift))
	a.route("PATCH", "/specialist/schedule/:id", staff, idBody((*service.Session).ChangeShift))
	a.route("DELETE", "/specialist/schedule/:id", staff, byID((*service.Session).RemoveShift))
	a.route("GET", "/availability", book, available("starts_at", false))
	a.route("GET", "/availability/slots", book, available("from", true))
	a.route("GET", "/appointments", all, read((*service.Session).Appointments))
	a.route("GET", "/appointments/:id", all, byID((*service.Session).Appointment))
	a.route("GET", "/appointments/:id/history", all, byID((*service.Session).History))
	a.route("POST", "/appointments", book, body((*service.Session).Book))
	a.route("PATCH", "/appointments/:id", book, idBody((*service.Session).ChangeAppointment))
}
