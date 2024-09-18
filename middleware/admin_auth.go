package middleware

import (
	"log"
	"net/http"
	"scream_server/util"
	"strings"

	"github.com/gin-gonic/gin"
)

func AdminAuthRequired(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		log.Println("Authorization header missing")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
		c.Abort()
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")

	claims, err := util.VerifyToken(tokenString)
	if err != nil {
		log.Printf("Token verification failed: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		c.Abort()
		return
	}

	// Check if the user has admin privileges
	if !claims.IsAdmin {
		log.Println("User does not have admin privileges")
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin privileges required"})
		c.Abort()
		return
	}

	c.Set("user_id", claims.UserId)
	c.Next()
}
