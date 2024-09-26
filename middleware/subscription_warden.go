package middleware

func SubscriptionWarden(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	userMessageCount := models.GetUserMessageCount(userID)
	if userMessageCount < 30 {
		c.Next()
	}

	lastSubscriptionPayment, err := models.GetMostRecentSubscriptionPayment(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get subscription payment"})
		return
	}

	if lastSubscriptionPayment.CreatedAt.AddDate(0, 0, 30).Before(time.Now()) {
		c.JSON(402, gin.H{"error": "Subscription expired"})
		return
	}

	//TODO: Update JWT claims to include subscription status
	c.Next()
}