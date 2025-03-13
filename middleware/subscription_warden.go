package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"scream_server/models"
)

func SubscriptionWarden(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Convert userID interface{} to uint
	userIDUint, ok := userID.(uint)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID type"})
		return
	}

	userMessageCount, err := models.GetUserMessageCount(userIDUint)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get message count"})
		return
	}

	if userMessageCount < 30 {
		c.Next()
		return
	}

	lastSubscriptionPayment, err := models.GetMostRecentSubscriptionPayment(userIDUint)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get subscription payment"})
		return
	}

	if lastSubscriptionPayment.CreatedAt.AddDate(0, 0, 30).Before(time.Now()) {
		c.JSON(http.StatusPaymentRequired, gin.H{"error": "Subscription expired"})
		return
	}

	//TODO: Update JWT claims to include subscription status
	c.Next()
}
