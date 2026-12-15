package repository

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func ErrorKind(e error) string {
	if errors.Is(e, pgx.ErrNoRows) {
		return "missing"
	}
	var p *pgconn.PgError
	if errors.As(e, &p) {
		switch p.Code {
		case "23505", "23P01", "23503", "40001", "40P01":
			return "conflict"
		case "22P02", "22003", "22008", "23502", "23514":
			return "invalid"
		}
	}
	return "internal"
}

var ErrNotFound = pgx.ErrNoRows
