package repository

import (
	"autoservice/internal/model"
)

const userCols = "id,email,full_name,phone,role,is_active,must_change_password,created_at,updated_at"

var profiles = map[model.Role]string{model.Client: "clients", model.Specialist: "specialists", model.Manager: "managers", model.Admin: "administrators"}

type UserRepository struct{ *connection }

func (t *UserRepository) Profile(id string, role model.Role) error {
	table, ok := profiles[role]
	if !ok {
		return ErrRole
	}
	return t.exec("INSERT INTO "+table+"(user_id) VALUES($1) ON CONFLICT DO NOTHING", id)
}

func (t *UserRepository) CreateUser(email, hash, name, phone string, role model.Role, temp bool) (model.Result, error) {
	r, e := t.id("INSERT INTO users(email,password_hash,full_name,phone,role,must_change_password) VALUES($1,$2,$3,$4,$5,$6) RETURNING id", email, hash, name, phone, role, temp)
	if e == nil {
		e = t.Profile(r.ID, role)
	}
	return r, e
}

func (t *UserRepository) HasAdmin() (bool, error) {
	return t.exists("SELECT EXISTS(SELECT FROM users WHERE role='ADMIN' AND is_active)")
}

func (t *UserRepository) Credentials(value string, byEmail bool) (model.Credentials, error) {
	var c model.Credentials
	field := "id=$1"
	if byEmail {
		field = "lower(email)=lower($1)"
	}
	e := t.tx.QueryRow(t.ctx, "SELECT "+userCols+",password_hash,token_version FROM users WHERE "+field, value).Scan(&c.User.ID, &c.User.Email, &c.User.FullName, &c.User.Phone, &c.User.Role, &c.User.IsActive, &c.User.MustChangePassword, &c.User.CreatedAt, &c.User.UpdatedAt, &c.PasswordHash, &c.Version)
	return c, e
}

func (t *UserRepository) User(id string) (model.User, error) {
	return one[model.User](t.connection, "SELECT "+userCols+" FROM users WHERE id=$1", id)
}

func (t *UserRepository) Users(u model.User) ([]model.User, error) {
	return many[model.User](t.connection, "SELECT "+userCols+" FROM users WHERE id=$1 OR $2='ADMIN' OR ($2='MANAGER' AND role IN ('CLIENT','SPECIALIST')) ORDER BY full_name,id", u.ID, u.Role)
}

func (t *UserRepository) EditUser(id string, name, phone *string, role *model.Role, active *bool) (model.Result, error) {
	if role != nil {
		if e := t.Profile(id, *role); e != nil {
			return model.Result{}, e
		}
	}
	return t.update(`UPDATE users SET full_name=coalesce($2,full_name),phone=coalesce($3,phone),role=coalesce($4,role),is_active=coalesce($5,is_active),token_version=token_version+CASE WHEN role<>coalesce($4,role) OR is_active<>coalesce($5,is_active) THEN 1 ELSE 0 END,updated_at=now() WHERE id=$1`, id, name, phone, role, active)
}

func (t *UserRepository) Password(id, h string, ver int64) (model.Result, error) {
	return t.update("UPDATE users SET password_hash=$2,token_version=token_version+1,must_change_password=false,updated_at=now() WHERE id=$1 AND token_version=$3", id, h, ver)
}

func (t *UserRepository) Settings() (model.Settings, error) {
	return one[model.Settings](t.connection, "SELECT shop_name FROM service_settings")
}

func (t *UserRepository) SetName(name string) (model.Result, error) {
	return t.update("UPDATE service_settings SET shop_name=$1", name)
}

func (t *UserRepository) Audit() ([]model.Audit, error) {
	return many[model.Audit](t.connection, "SELECT * FROM audit_log ORDER BY id DESC LIMIT 500")
}

func (t *UserRepository) HasOpenAssignments(id string) (bool, error) {
	return t.exists(`SELECT EXISTS(SELECT FROM appointments WHERE (client_id=$1 OR specialist_id=$1) AND status IN ('NEW','CONFIRMED','IN_PROGRESS')) OR EXISTS(SELECT FROM consultations WHERE (client_id=$1 OR specialist_id=$1) AND status IN ('REQUESTED','OPEN'))`, id)
}
