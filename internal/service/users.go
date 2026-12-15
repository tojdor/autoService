package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"autoservice/internal/model"
	"autoservice/internal/repository"
)

type UserService struct{ *scope }

type AccountInput struct {
	Email    string     `json:"email"`
	Password string     `json:"password"`
	Name     string     `json:"full_name"`
	Phone    string     `json:"phone"`
	Role     model.Role `json:"role"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RefreshInput struct {
	Token string `json:"refresh_token"`
}

type PasswordInput struct {
	Old string `json:"old_password"`
	New string `json:"new_password"`
}

type ProfileInput struct {
	Name  *string `json:"full_name"`
	Phone *string `json:"phone"`
}

type UserEdit struct {
	ProfileInput
	Role   *model.Role `json:"role"`
	Active *bool       `json:"is_active"`
}

func hash(p string) (string, error) {
	if utf8.RuneCountInString(p) < 8 || len(p) > 72 {
		return "", invalid("Пароль: от 8 символов до 72 байт")
	}
	b, e := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	return string(b), e
}

func (s *UserService) create(v AccountInput, temp bool) (model.Result, error) {
	email := strings.ToLower(strings.TrimSpace(v.Email))
	address, e := mail.ParseAddress(email)
	if e != nil || email != address.Address || !nonempty(v.Name) || !nonempty(v.Phone) || !has(v.Role, All.Roles...) {
		return model.Result{}, invalid("Проверьте почту, имя, телефон и роль")
	}
	h, e := hash(v.Password)
	if e != nil {
		return model.Result{}, e
	}
	return s.repo.Users.CreateUser(email, h, strings.TrimSpace(v.Name), strings.TrimSpace(v.Phone), v.Role, temp)
}

func (a *App) Bootstrap(ctx context.Context, email, pass, phone string) error {
	return a.DB.Transaction(ctx, func(t *repository.Tx) error {
		if e := t.LockAccounts(); e != nil {
			return e
		}
		ok, e := t.Users.HasAdmin()
		if e != nil || ok {
			return e
		}
		s := newSession(a, t)
		_, e = s.create(AccountInput{email, pass, "Администратор", phone, model.Admin}, true)
		return e
	})
}

func (s *UserService) Register(v AccountInput) (Tokens, error) {
	if v.Role != "" && v.Role != model.Client {
		return Tokens{}, Denied
	}
	v.Role = model.Client
	r, e := s.create(v, false)
	if e != nil {
		return Tokens{}, e
	}
	c, e := s.repo.Users.Credentials(r.ID, false)
	if e != nil {
		return Tokens{}, e
	}
	return s.tokens(c)
}

func (s *UserService) Login(v LoginInput) (Tokens, error) {
	c, e := s.repo.Users.Credentials(strings.TrimSpace(v.Email), true)
	if errors.Is(e, repository.ErrNotFound) {
		return Tokens{}, Unauthorized
	}
	if e != nil {
		return Tokens{}, e
	}
	if !c.User.IsActive || bcrypt.CompareHashAndPassword([]byte(c.PasswordHash), []byte(v.Password)) != nil {
		return Tokens{}, Unauthorized
	}
	if e = s.repo.Log(c.User.ID, "LOGIN", "users", &c.User.ID); e != nil {
		return Tokens{}, e
	}
	return s.tokens(c)
}

func (s *UserService) ChangePassword(v PasswordInput) (model.Result, error) {
	c, e := s.repo.Users.Credentials(s.user.ID, false)
	if e != nil {
		return model.Result{}, e
	}
	if bcrypt.CompareHashAndPassword([]byte(c.PasswordHash), []byte(v.Old)) != nil {
		return model.Result{}, Unauthorized
	}
	if v.New == v.Old {
		return model.Result{}, invalid("Нужен новый пароль")
	}
	h, e := hash(v.New)
	if e != nil {
		return model.Result{}, e
	}
	return s.repo.Users.Password(s.user.ID, h, c.Version)
}

func (s *UserService) Me() (model.User, error)      { return s.user, nil }
func (s *UserService) Users() ([]model.User, error) { return s.repo.Users.Users(s.user) }
func (s *UserService) AddUser(v AccountInput) (model.Result, error) {
	r, e := s.create(v, true)
	return s.record(r, e, "CREATE_USER", "users", "")
}

func (s *UserService) EditUser(id string, v UserEdit) (model.Result, error) {
	if e := s.repo.LockAccounts(); e != nil {
		return model.Result{}, e
	}
	if v.Role != nil && !has(*v.Role, All.Roles...) {
		return model.Result{}, invalid("Неизвестная роль")
	}
	if id == s.user.ID && (v.Role != nil && *v.Role != model.Admin || v.Active != nil && !*v.Active) {
		return model.Result{}, conflict("Нельзя снять собственный административный доступ")
	}
	if e := s.repo.LockSchedule(); e != nil {
		return model.Result{}, e
	}
	caller, e := s.repo.Users.Credentials(s.user.ID, false)
	if e != nil {
		return model.Result{}, e
	}
	if caller.Version != s.version || caller.User.Role != model.Admin || !caller.User.IsActive {
		return model.Result{}, Unauthorized
	}
	target, e := s.repo.Users.User(id)
	if e != nil {
		return model.Result{}, e
	}
	if (v.Role != nil && *v.Role != target.Role) || (v.Active != nil && !*v.Active) {
		busy, e := s.repo.Users.HasOpenAssignments(id)
		if e != nil {
			return model.Result{}, e
		}
		if busy {
			return model.Result{}, conflict("У пользователя есть активные записи или консультации")
		}
	}
	r, e := s.repo.Users.EditUser(id, v.Name, v.Phone, v.Role, v.Active)
	return s.record(r, e, "EDIT_USER", "users", id)
}

func (s *UserService) EditMe(v ProfileInput) (model.Result, error) {
	return s.repo.Users.EditUser(s.user.ID, v.Name, v.Phone, nil, nil)
}

func (s *UserService) Settings() (model.Settings, error) { return s.repo.Users.Settings() }
func (s *UserService) SetSettings(v model.Settings) (model.Result, error) {
	r, e := s.repo.Users.SetName(v.ShopName)
	return s.record(r, e, "EDIT_SETTINGS", "settings", "")
}

func (s *UserService) Audit() ([]model.Audit, error) { return s.repo.Users.Audit() }
