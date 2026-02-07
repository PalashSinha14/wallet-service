package handler

import "github.com/gin-gonic/gin"

func AdminCredit(c *gin.Context) {
	c.JSON(201, gin.H{"status": "admin credit success"})
}
