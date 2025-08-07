package main

import (
	"github.com/gin-gonic/gin"
	"net/http"

	// Import from private submodule
	"github.com/shahincsejnu/git-submodule-poc-private/auth"
	"github.com/shahincsejnu/git-submodule-poc-private/services"
)

func main() {
	r := gin.Default()

	// Public endpoints
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// Protected endpoints using private auth
	protected := r.Group("/api")
	protected.Use(auth.ValidateAPIKey())
	{
		protected.GET("/secret/:id", getSecretData)
	}

	r.Run(":8080")
}

func getSecretData(c *gin.Context) {
	userID := c.Param("id")

	// Use private service
	data, err := services.GetSecretData(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}
