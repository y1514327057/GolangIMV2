package httpapi

import (
	"golangim/internal/httpapi/handler"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Users *handler.UserHandler
}
type Middlewares struct {
	CheckOrigin gin.HandlerFunc
	RequireAuth gin.HandlerFunc
}

func NewRouter(h Handlers, m Middlewares) *gin.Engine {
	router := gin.Default()

	router.GET("/", handler.Home)
	router.GET("/healthz", handler.Health)
	api := router.Group("/api")
	api.Use(m.CheckOrigin)
	registerUserRoutes(api, h.Users, m.RequireAuth)

	return router
}
