package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"autoservice/internal/service"
)

func Router(app *service.App, corsOrigins string) http.Handler {
	// study
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	allowed := strings.Fields(corsOrigins)
	r.Use(func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Header("Vary", "Origin")
			for _, v := range allowed {
				if v == origin {
					c.Header("Access-Control-Allow-Origin", v)
					c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
					c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
					if c.Request.Method == "OPTIONS" {
						c.AbortWithStatus(204)
						return
					}
					break
				}
			}
		}
		c.Next()
	})
	// end-study
	r.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if app.Health(ctx) != nil {
			c.JSON(503, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(200, gin.H{"status": "ok"})
	})
	a := api{app, r.Group("/api")}
	a.accounts()
	a.catalog()
	a.booking()
	a.repair()
	a.chat()
	return r
}
