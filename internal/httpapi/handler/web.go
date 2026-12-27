package handler

import (
	"net/http"

	"golangim/web"

	"github.com/gin-gonic/gin"
)

func Home(c *gin.Context) {
	c.Data(
		http.StatusOK,
		"text/html; charset=utf-8",
		web.IndexHTML,
	)
}
