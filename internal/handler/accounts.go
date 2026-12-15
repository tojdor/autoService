package handler

import (
	"autoservice/internal/model"
	"autoservice/internal/service"
)

func (a api) accounts() {
	all := service.All
	pub := service.Public
	admin := service.Only(model.Admin)
	temp := service.All
	temp.PasswordOnly = true
	a.route("POST", "/auth/register", pub, body((*service.Session).Register))
	a.route("POST", "/auth/login", pub, body((*service.Session).Login))
	a.route("POST", "/auth/refresh", pub, body((*service.Session).Refresh))
	a.route("POST", "/auth/password", temp, body((*service.Session).ChangePassword))
	a.route("GET", "/users/me", all, read((*service.Session).Me))
	a.route("PATCH", "/users/me", all, body((*service.Session).EditMe))
	a.route("GET", "/users", all, read((*service.Session).Users))
	a.route("POST", "/users", admin, body((*service.Session).AddUser))
	a.route("PATCH", "/users/:id", admin, idBody((*service.Session).EditUser))
	a.route("GET", "/settings", all, read((*service.Session).Settings))
	a.route("PATCH", "/settings", admin, body((*service.Session).SetSettings))
	a.route("GET", "/audit", admin, read((*service.Session).Audit))
}
