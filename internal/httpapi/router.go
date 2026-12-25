package httpapi

import (
	"golangim/internal/httpapi/handler"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	router := gin.Default()

	router.GET("/healthz", handler.Health)

	return router
}