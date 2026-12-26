package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"golangim/internal/model"
	"golangim/internal/service"
	"golangim/internal/token"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	users        *service.UserService
	tokens       *token.Manager
	cookieSecure bool
}

func NewUserHandler(
	users *service.UserService,
	tokens *token.Manager,
	cookieSecure bool,
) *UserHandler {
	return &UserHandler{
		users:        users,
		tokens:       tokens,
		cookieSecure: cookieSecure,
	}
}

type registerRequest struct {
	Account  string `json:"account"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

func (h *UserHandler) Register(c *gin.Context) {
	//数限制 HTTP 请求体的大小
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		64*1024,
	)

	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求体必须是有效JSON，且不超过64KiB",
		})
		return
	}

	ctx, cancel := context.WithTimeout(
		c.Request.Context(),
		5*time.Second,
	)
	defer cancel()

	user, err := h.users.Register(ctx, service.RegisterInput{
		Account:  req.Account,
		Password: req.Password,
		Nickname: req.Nickname,
	})

	switch {
	case errors.Is(err, service.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return

	case errors.Is(err, model.ErrAccountExists):
		c.JSON(http.StatusConflict, gin.H{"error": "账号已存在"})
		return

	case errors.Is(err, context.DeadlineExceeded):
		c.JSON(http.StatusGatewayTimeout, gin.H{"error": "注册超时"})
		return

	case err != nil:
		slog.Error("注册失败", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "注册失败，请稍后重试",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":       strconv.FormatUint(user.ID, 10),
		"account":  user.Account,
		"nickname": user.Nickname,
	})
}
