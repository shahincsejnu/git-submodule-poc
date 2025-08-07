package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// PublicHandler handles public API requests
func PublicHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "This is a public endpoint",
		"version": "1.0.0",
	})
}

// InfoHandler returns API information
func InfoHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"api":     "Git Submodule POC",
		"version": "1.0.0",
		"status":  "active",
	})
}
