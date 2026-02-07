package handler

import "github.com/gin-gonic/gin"

func GetMe(c *gin.Context) {
	c.JSON(200, gin.H{
		"user_id": c.GetInt("user_id"),
	})
}
