package middleware

import (
	"net/http"

	"golangim/internal/token"

	"github.com/gin-gonic/gin"
)

const (
	CookieName = "im_session"
	userIDKey  = "authenticated_user_id"
)

// 把可信用户 ID 放进 Gin 上下文
func CheckOrigin(expected string) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		//按照 HTTP 语义，这三种方法属于安全方法（Safe Methods），设计上不应主动修改服务器上的业务状态。
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}

		if c.GetHeader("Origin") != expected {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "请求来源不允许",
			})
			return
		}

		c.Next()
	}
}

func RequireAuth(tokens *token.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, err := c.Cookie(CookieName)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "请先登录",
			})
			return
		}

		id, err := tokens.Parse(raw)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "登录凭证无效或已过期",
			})
			return
		}

		c.Set(userIDKey, id)
		c.Next()
	}
}

func UserID(c *gin.Context) uint64 {
	return c.GetUint64(userIDKey)
}
