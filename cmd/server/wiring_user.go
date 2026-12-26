package main

import (
	"golangim/internal/httpapi/handler"
	mysqlrepo "golangim/internal/repository/mysql"
	"golangim/internal/service"
	"golangim/internal/token"

	"gorm.io/gorm"
)

// 用户模块。
func buildUserHandler(
	db *gorm.DB,
	tokens *token.Manager,
	cookieSecure bool,
) *handler.UserHandler {
	userRepo := mysqlrepo.NewUserRepository(db)
	userService := service.NewUserService(userRepo)

	return handler.NewUserHandler(userService, tokens, cookieSecure)
}
