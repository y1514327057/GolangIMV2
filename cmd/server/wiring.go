package main

import (
	"golangim/internal/httpapi"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 汇总各模块，创建路由。
func buildRouter(db *gorm.DB) *gin.Engine {
	return httpapi.NewRouter(httpapi.Handlers{
		Users: buildUserHandler(db),
	})
}
