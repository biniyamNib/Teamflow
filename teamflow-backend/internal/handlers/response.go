package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func success(c *gin.Context, status int, message string, data any) {
	c.JSON(status, gin.H{"success": true, "message": message, "data": data})
}

func failure(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"success": false, "message": message})
}

func internalError(c *gin.Context) {
	failure(c, http.StatusInternalServerError, "An unexpected error occurred")
}
