package handler

import (
	"autoservice/internal/model"
	"autoservice/internal/service"
)

func (a api) catalog() {
	all := service.All
	client := service.Only(model.Client)
	admin := service.Only(model.Admin)
	catalog := service.Only(model.Admin, model.Manager)
	a.route("GET", "/cars", all, query("client_id", (*service.Session).Cars))
	a.route("POST", "/cars", client, idBody((*service.Session).SaveCar))
	a.route("PUT", "/cars/:id", client, idBody((*service.Session).SaveCar))
	a.route("DELETE", "/cars/:id", client, byID((*service.Session).RemoveCar))
	a.route("GET", "/services", all, read((*service.Session).Services))
	a.route("POST", "/services", admin, idBody((*service.Session).SaveService))
	a.route("PUT", "/services/:id", admin, idBody((*service.Session).SaveService))
	a.route("GET", "/spare-parts", service.Only(model.Admin, model.Manager, model.Specialist), read((*service.Session).Parts))
	a.route("POST", "/spare-parts", catalog, idBody((*service.Session).SavePart))
	a.route("PUT", "/spare-parts/:id", catalog, idBody((*service.Session).SavePart))
}
