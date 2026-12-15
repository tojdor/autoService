package main

import (
	"autoservice/internal/handler"
	"autoservice/internal/repository"
	"autoservice/internal/service"
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		return errors.New("JWT_SECRET must contain at least 32 bytes")
	}
	pool, e := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		return e
	}
	defer pool.Close()
	app := &service.App{DB: repository.Store{Pool: pool}, Secret: []byte(secret)}
	if e = app.Bootstrap(ctx, os.Getenv("ADMIN_EMAIL"), os.Getenv("ADMIN_PASSWORD"), os.Getenv("ADMIN_PHONE")); e != nil {
		return e
	}
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	srv := http.Server{
		Addr: addr, 
		Handler: handler.Router(app, os.Getenv("CORS_ORIGINS")), 
		ReadHeaderTimeout: 5 * time.Second, 
		ReadTimeout: 20 * time.Second, 
		WriteTimeout: 20 * time.Second, 
		IdleTimeout: 60 * time.Second,
	}
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	select {
	case e = <-done:
		return e
	case <-ctx.Done():
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return srv.Shutdown(ctx)
	}
}
func main() {
	if e := run(); e != nil {
		slog.Error("server", "error", e)
		os.Exit(1)
	}
}
