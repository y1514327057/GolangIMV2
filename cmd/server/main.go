package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// 创建路由，包含默认的请求日志和 panic 恢复中间件。
	router := gin.Default()

	// 注册接口：收到 GET /healthz 时，执行这个函数。
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	// 在本机的 8080 端口启动服务。
	if err := router.Run("127.0.0.1:8080"); err != nil {
		log.Fatal(err)
	}
}
