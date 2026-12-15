package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"autoservice/internal/model"
	"autoservice/internal/repository"
)

type App struct {
	DB     repository.Store
	Secret []byte
}

type scope struct {
	repo    *repository.Tx
	app     *App
	user    model.User
	version int64
}

type Session struct {
	*scope
	UserService
	CatalogService
	BookingService
	RepairService
	CommunicationService
}

func newSession(a *App, t *repository.Tx) *Session {
	c := &scope{app: a, repo: t}
	return &Session{scope: c, UserService: UserService{c}, CatalogService: CatalogService{c}, BookingService: BookingService{c}, RepairService: RepairService{c}, CommunicationService: CommunicationService{c}}
}

type Problem struct{ Kind, Message string }

func (p Problem) Error() string { return p.Message }
func invalid(m string) error    { return Problem{"invalid", m} }
func conflict(m string) error   { return Problem{"conflict", m} }

var Denied = Problem{"denied", "Недостаточно прав"}
var Unauthorized = Problem{"auth", "Проверьте учётные данные или токен"}

type Policy struct {
	Roles        []model.Role
	PasswordOnly bool
}

var Public = Policy{}
var All = Policy{Roles: []model.Role{model.Client, model.Specialist, model.Manager, model.Admin}}

func Only(roles ...model.Role) Policy { return Policy{Roles: roles} }
func has[T comparable](v T, values ...T) bool {
	for _, x := range values {
		if x == v {
			return true
		}
	}
	return false
}

func (a *App) Run(ctx context.Context, token string, policy Policy, fn func(*Session) (any, error)) (any, error) {
	var out any
	e := a.DB.Transaction(ctx, func(tx *repository.Tx) error {
		s := newSession(a, tx)
		if len(policy.Roles) > 0 {
			c, e := s.verify(token, "access")
			if e != nil {
				return e
			}
			if !has(c.User.Role, policy.Roles...) {
				return Denied
			}
			if c.User.MustChangePassword && !policy.PasswordOnly {
				return Problem{"denied", "Сначала смените временный пароль"}
			}
			s.user = c.User
			s.version = c.Version
			if e = tx.Actor(c.User.ID); e != nil {
				return e
			}
		}
		var e error
		out, e = fn(s)
		return e
	})
	return out, e
}

type claims struct {
	Kind    string     `json:"kind"`
	Version int64      `json:"version"`
	Role    model.Role `json:"role"`
	jwt.RegisteredClaims
}

func (s *scope) verify(raw, kind string) (model.Credentials, error) {
	var zero model.Credentials
	c := new(claims)
	_, e := jwt.ParseWithClaims(raw, c, func(*jwt.Token) (any, error) { return s.app.Secret, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("autoservice"), jwt.WithExpirationRequired())
	if e != nil || c.Kind != kind {
		return zero, Unauthorized
	}
	v, e := s.repo.Users.Credentials(c.Subject, false)
	if errors.Is(e, repository.ErrNotFound) {
		return zero, Unauthorized
	}
	if e != nil {
		return zero, e
	}
	if !v.User.IsActive || v.Version != c.Version || v.User.Role != c.Role {
		return zero, Unauthorized
	}
	return v, nil
}

type Tokens struct {
	ID         string     `json:"id"`
	Role       model.Role `json:"role"`
	MustChange bool       `json:"must_change_password"`
	Access     string     `json:"access_token"`
	Refresh    string     `json:"refresh_token"`
}

func (s *scope) tokens(c model.Credentials) (Tokens, error) {
	sign := func(kind string, ttl time.Duration) (string, error) {
		return jwt.NewWithClaims(jwt.SigningMethodHS256, claims{kind, c.Version, c.User.Role, jwt.RegisteredClaims{Subject: c.User.ID, Issuer: "autoservice", ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl))}}).SignedString(s.app.Secret)
	}
	a, e := sign("access", 15*time.Minute)
	if e != nil {
		return Tokens{}, e
	}
	r, e := sign("refresh", 7*24*time.Hour)
	return Tokens{c.User.ID, c.User.Role, c.User.MustChangePassword, a, r}, e
}

func (s *UserService) Refresh(v RefreshInput) (Tokens, error) {
	c, e := s.verify(v.Token, "refresh")
	if e != nil {
		return Tokens{}, e
	}
	return s.tokens(c)
}

func (s *scope) record(r model.Result, e error, action, kind, id string) (model.Result, error) {
	if e != nil {
		return r, e
	}
	if id == "" {
		id = r.ID
	}
	var target *string
	if id != "" {
		target = &id
	}
	return r, s.repo.Log(s.user.ID, action, kind, target)
}

func nonempty(s string) bool { return strings.TrimSpace(s) != "" }
func PublicError(e error) Problem {
	var p Problem
	if errors.As(e, &p) {
		return p
	}
	switch repository.ErrorKind(e) {
	case "missing":
		return Problem{"missing", "Объект не найден"}
	case "conflict":
		return Problem{"conflict", "Конфликт данных или занятый интервал"}
	case "invalid":
		return Problem{"invalid", "Недопустимое значение поля"}
	}
	return Problem{"internal", "Ошибка сервера"}
}

func (a *App) Health(ctx context.Context) error { return a.DB.Ping(ctx) }
