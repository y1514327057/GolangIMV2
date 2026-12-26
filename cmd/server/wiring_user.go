package main

import (
	"golangim/internal/httpapi/handler"
	mysqlrepo "golangim/internal/repository/mysql"
	"golangim/internal/service"

	"gorm.io/gorm"
)

// 用户模块。
func buildUserHandler(db *gorm.DB) *handler.UserHandler {
	userRepo := mysqlrepo.NewUserRepository(db)
	userService := service.NewUserService(userRepo)

	return handler.NewUserHandler(userService)
}
