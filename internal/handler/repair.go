package handler

import (
	"autoservice/internal/model"
	"autoservice/internal/service"
)

func (a api) repair() {
	all := service.All
	client := service.Only(model.Client)
	manager := service.Only(model.Manager)
	spec := service.Only(model.Specialist)
	staff := service.Only(model.Manager, model.Specialist)
	a.route("GET", "/work-orders", all, query("car_id", (*service.Session).Orders))
	a.route("GET", "/work-orders/:id", all, byID((*service.Session).Order))
	a.route("POST", "/work-orders", manager, body((*service.Session).CreateOrder))
	a.route("PATCH", "/work-orders/:id", staff, idBody((*service.Session).ChangeOrder))
	a.route("POST", "/work-orders/:id/works", manager, idBody((*service.Session).AddWork))
	a.route("GET", "/specialist/works", spec, read((*service.Session).Works))
	a.route("PATCH", "/specialist/works/:id", spec, idBody((*service.Session).ChangeWork))
	a.route("POST", "/spare-parts/orders", staff, body((*service.Session).RequestPart))
	a.route("PATCH", "/spare-parts/orders/:id", manager, idBody((*service.Session).ChangePart))
	a.route("GET", "/notifications", client, read((*service.Session).Notifications))
}
