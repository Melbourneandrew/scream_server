package admin_controllers

import (
	"net/http"
	"strconv"

	"scream_server/models"

	"github.com/gin-gonic/gin"
)

func GetUserProfile(c *gin.Context) {
	userIDStr := c.Query("user_id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	profile, err := models.GetUserProfile(uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user profile"})
		return
	}

	// Add token usage information
	messages, err := models.GetAllMessagesByUser(uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve messages"})
		return
	}

	promptTokenCount := 0
	responseTokenCount := 0

	for _, msg := range messages {
		promptTokenCount += msg.PromptTokenCount
		responseTokenCount += msg.ResponseTokenCount
	}

	// Add token usage to the user profile response
	c.JSON(http.StatusOK, gin.H{
		"user_id":              userID,
		"profile":              profile,
		"prompt_token_count":   promptTokenCount,
		"response_token_count": responseTokenCount,
		"total_token_count":    promptTokenCount + responseTokenCount,
	})
}
