package httpapi

import (
	"golangim/internal/httpapi/handler"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Users *handler.UserHandler
}

func NewRouter(h Handlers) *gin.Engine {
	router := gin.Default()

	router.GET("/healthz", handler.Health)

	api := router.Group("/api")
	registerUserRoutes(api, h.Users)

	return router
}
