package httpapi

import (
	"golangim/internal/httpapi/handler"

	"github.com/gin-gonic/gin"
)

func registerUserRoutes(
	api *gin.RouterGroup,
	users *handler.UserHandler,
) {
	userGroup := api.Group("/users")
	{
		userGroup.POST("/register", users.Register)
	}
}
