package httpapi

import (
	"golangim/internal/httpapi/handler"

	"github.com/gin-gonic/gin"
)

func registerWebSocketRoutes(
	api *gin.RouterGroup,
	ws *handler.WebSocketHandler,
	requireAuth gin.HandlerFunc,
) {
	api.GET("/ws", requireAuth, ws.Connect)
}
