package main

import (
	"golangim/internal/config"
	"golangim/internal/httpapi"
	"golangim/internal/httpapi/middleware"
	"golangim/internal/token"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 汇总各模块，创建路由。
func buildRouter(
	db *gorm.DB,
	tokens *token.Manager,
	cfg config.Config,
) *gin.Engine {
	//分别创建自己路由
	return httpapi.NewRouter(
		httpapi.Handlers{
			Users:     buildUserHandler(db, tokens, cfg.CookieSecure),
			WebSocket: buildWebSocketHandler(cfg.AppOrigin),
		},
		httpapi.Middlewares{
			CheckOrigin: middleware.CheckOrigin(cfg.AppOrigin),
			RequireAuth: middleware.RequireAuth(tokens),
		},
	)
}
