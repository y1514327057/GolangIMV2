package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"golangim/internal/httpapi/middleware"
	"golangim/internal/model"
	"golangim/internal/service"

	"github.com/gin-gonic/gin"
)

func (h *UserHandler) Login(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Request.Body = http.MaxBytesReader(
		c.Writer, c.Request.Body, 64*1024,
	)

	var req struct {
		Account  string `json:"account" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请提供有效的账号和密码JSON",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	user, err := h.users.Login(ctx, service.LoginInput{
		Account:  req.Account,
		Password: req.Password,
	})
	if err != nil {
		writeAuthError(c, err)
		return
	}

	raw, expires, err := h.tokens.Issue(user.ID)
	if err != nil {
		writeAuthError(c, err)
		return
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     middleware.CookieName,
		Value:    raw,
		Path:     "/api",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteStrictMode,
		Expires:  expires,
	})

	c.JSON(http.StatusOK, gin.H{
		"user":       publicUser(user),
		"expires_at": expires,
	})
}

func (h *UserHandler) Me(c *gin.Context) {
	//禁止缓存
	c.Header("Cache-Control", "no-store")

	id := middleware.UserID(c)
	if id == 0 {
		writeAuthError(c, service.ErrUnauthenticated)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	user, err := h.users.CurrentUser(ctx, id)
	if err != nil {
		writeAuthError(c, err)
		return
	}

	c.JSON(http.StatusOK, publicUser(user))
}

func publicUser(user *model.User) gin.H {
	return gin.H{
		"id":       strconv.FormatUint(user.ID, 10),
		"account":  user.Account,
		"nickname": user.Nickname,
	}
}

func writeAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidCredentials):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "账号或密码错误"})
	case errors.Is(err, service.ErrUnauthenticated):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "登录已失效"})
	case errors.Is(err, context.DeadlineExceeded):
		c.JSON(http.StatusGatewayTimeout, gin.H{"error": "请求超时"})
	default:
		slog.Error("用户认证请求失败", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "请求失败，请稍后重试",
		})
	}
}
