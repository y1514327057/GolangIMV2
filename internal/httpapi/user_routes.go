package httpapi

import (
	"golangim/internal/httpapi/handler"

	"github.com/gin-gonic/gin"
)

func registerUserRoutes(
	api *gin.RouterGroup,
	users *handler.UserHandler,
	requireAuth gin.HandlerFunc,
) {
	userGroup := api.Group("/users")
	{
		userGroup.POST("/register", users.Register)
		userGroup.POST("/login", users.Login)

		authenticated := userGroup.Group("", requireAuth)
		authenticated.GET("/me", users.Me)
	}

}
