package admin_controllers

import (
	"net/http"
	"time"

	"scream_server/models"

	"github.com/gin-gonic/gin"
)

func GetStats(c *gin.Context) {
	// Get total number of users
	totalUsers, err := models.GetTotalUserCount()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve total user count"})
		return
	}

	// Get number of active users in the last day
	oneDayAgo := time.Now().AddDate(0, 0, -1)
	activeUsers, err := models.GetActiveUserCount(oneDayAgo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve active user count"})
		return
	}

	// Get total message count
	totalMessages, err := models.GetTotalMessageCount()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve total message count"})
		return
	}

	// Respond with the stats
	c.JSON(http.StatusOK, gin.H{
		"total_users":    totalUsers,
		"active_users":   activeUsers,
		"total_messages": totalMessages,
	})
}
