package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Pong(c *gin.Context) {
	name := c.Param("name")
	uid := c.DefaultQuery("uuid", "default-uuid-1122343")

	c.JSON(http.StatusOK, gin.H{
		"message": "pong" + name,
		"uuid":    uid,
	})
}
