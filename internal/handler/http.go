package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"autoservice/internal/service"
)

type endpoint func(*service.Session, *gin.Context) (any, error)
type api struct {
	app    *service.App
	routes *gin.RouterGroup
}

func fail(c *gin.Context, e error) {
	p := service.PublicError(e)
	code := map[string]int{"invalid": 400, "auth": 401, "denied": 403, "missing": 404, "conflict": 409, "internal": 500}[p.Kind]
	if code == 500 {
		slog.Error("request failed", "route", c.FullPath(), "error", e)
	}
	c.JSON(code, gin.H{"error": p.Message})
}

func (a api) route(method, path string, p service.Policy, fn endpoint) {
	a.routes.Handle(method, path, func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()
		c.Header("Cache-Control", "no-store")
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok {
			token = ""
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
		out, e := a.app.Run(ctx, token, p, func(s *service.Session) (any, error) { return fn(s, c) })
		if e != nil {
			fail(c, e)
			return
		}
		c.JSON(http.StatusOK, out)
	})
}

//study
func read[T any](fn func(*service.Session) (T, error)) endpoint {
	return func(s *service.Session, c *gin.Context) (any, error) { return fn(s) }
}

func byID[T any](fn func(*service.Session, string) (T, error)) endpoint {
	return func(s *service.Session, c *gin.Context) (any, error) { return fn(s, c.Param("id")) }
}

func query[T any](key string, fn func(*service.Session, *string) (T, error)) endpoint {
	return func(s *service.Session, c *gin.Context) (any, error) {
		var value *string
		if str := c.Query(key); str != "" {
			value = &str
		}
		return fn(s, value)
	}
}

func decode[T any](c *gin.Context) (T, error) {
	var ptr *T
	d := json.NewDecoder(c.Request.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(&ptr); e != nil || ptr == nil || !errors.Is(d.Decode(new(any)), io.EOF) {
		var z T
		return z, service.Problem{Kind: "invalid", Message: "Проверьте формат и поля JSON"}
	}
	return *ptr, nil
}

func body[I, O any](fn func(*service.Session, I) (O, error)) endpoint {
	return func(s *service.Session, c *gin.Context) (any, error) {
		v, e := decode[I](c)
		if e != nil {
			return nil, e
		}
		return fn(s, v)
	}
}

func idBody[I, O any](fn func(*service.Session, string, I) (O, error)) endpoint {
	return func(s *service.Session, c *gin.Context) (any, error) {
		v, e := decode[I](c)
		if e != nil {
			return nil, e
		}
		return fn(s, c.Param("id"), v)
	}
}
//end-study

func available(key string, day bool) endpoint {
	return func(s *service.Session, c *gin.Context) (any, error) {
		t, e := time.Parse(time.RFC3339, c.Query(key))
		if e != nil {
			return nil, service.Problem{Kind: "invalid", Message: "Укажите время в RFC3339"}
		}
		return s.Slots(c.Query("service_id"), t, day)
	}
}
