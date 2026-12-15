package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"autoservice/internal/model"
)

type Store struct{ Pool *pgxpool.Pool }
type connection struct {
	ctx context.Context
	tx  pgx.Tx
}

type Tx struct {
	*connection
	Users    UserRepository
	Catalog  CatalogRepository
	Bookings BookingRepository
	Repairs  RepairRepository
	Chat     CommunicationRepository
}

func (s Store) Transaction(ctx context.Context, fn func(*Tx) error) error {
	return pgx.BeginFunc(ctx, s.Pool, func(t pgx.Tx) error {
		c := &connection{ctx: ctx, tx: t}
		return fn(&Tx{connection: c, Users: UserRepository{c}, Catalog: CatalogRepository{c}, Bookings: BookingRepository{c}, Repairs: RepairRepository{c}, Chat: CommunicationRepository{c}})
	})
}

func (t *connection) exec(sql string, args ...any) error {
	_, e := t.tx.Exec(t.ctx, sql, args...)
	return e
}

func (t *connection) update(sql string, args ...any) (model.Result, error) {
	tag, e := t.tx.Exec(t.ctx, sql, args...)
	if e == nil && tag.RowsAffected() == 0 {
		e = pgx.ErrNoRows
	}
	return model.Result{OK: e == nil}, e
}

func (t *connection) id(sql string, args ...any) (model.Result, error) {
	var id string
	e := t.tx.QueryRow(t.ctx, sql, args...).Scan(&id)
	return model.Result{ID: id}, e
}

func (t *Tx) Actor(id string) error {
	return t.exec("SELECT set_config('autoservice.actor_id',$1,true)", id)
}

// Scheduling, appointment and repair writes acquire the same lock before reading state.
// PostgreSQL exclusion constraints remain the final guard against overlapping reservations.
func (t *Tx) LockSchedule() error { return t.exec("SELECT pg_advisory_xact_lock(178621)") }
func (t *Tx) LockAccounts() error { return t.exec("SELECT pg_advisory_xact_lock(178622)") }
func (t *Tx) Log(actor, action, kind string, id *string) error {
	return t.exec("INSERT INTO audit_log(actor_id,action,target_type,target_id) VALUES($1,$2,$3,$4)", actor, action, kind, id)
}

func many[T any](t *connection, sql string, args ...any) ([]T, error) {
	rows, e := t.tx.Query(t.ctx, "SELECT to_jsonb(r) FROM ("+sql+") r", args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		var v T
		var b []byte
		if e = rows.Scan(&b); e != nil {
			return nil, e
		}
		if e = json.Unmarshal(b, &v); e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func one[T any](t *connection, sql string, args ...any) (T, error) {
	var v T
	var b []byte
	e := t.tx.QueryRow(t.ctx, "SELECT to_jsonb(r) FROM ("+sql+") r", args...).Scan(&b)
	if e == nil {
		e = json.Unmarshal(b, &v)
	}
	return v, e
}

func (t *connection) exists(sql string, args ...any) (bool, error) {
	var b bool
	e := t.tx.QueryRow(t.ctx, sql, args...).Scan(&b)
	return b, e
}

var ErrRole = errors.New("unknown role")

func (s Store) Ping(ctx context.Context) error { return s.Pool.Ping(ctx) }
