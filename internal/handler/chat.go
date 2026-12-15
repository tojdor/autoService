package handler

import (
	"autoservice/internal/model"
	"autoservice/internal/service"
)

func (a api) chat() {
	client := service.Only(model.Client)
	spec := service.Only(model.Specialist)
	chat := service.Only(model.Client, model.Manager, model.Specialist)
	a.route("GET", "/contacts", chat, read((*service.Session).Contacts))
	a.route("GET", "/messages", chat, read((*service.Session).Messages))
	a.route("POST", "/messages", chat, body((*service.Session).Send))
	a.route("PATCH", "/messages/:id/read", chat, byID((*service.Session).ReadMessage))
	a.route("GET", "/consultations", chat, read((*service.Session).Consultations))
	a.route("POST", "/consultations", client, body((*service.Session).RequestConsult))
	a.route("PATCH", "/consultations/:id/decision", spec, idBody((*service.Session).DecideConsult))
	a.route("PATCH", "/consultations/:id/finish", service.Only(model.Client, model.Specialist), byID((*service.Session).FinishConsult))
}
