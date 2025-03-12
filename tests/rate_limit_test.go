package tests

import (
	"scream_server/middleware"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"net/http"
	"net/http/httptest"
)

func TestLeakyBucketRateLimiter(t *testing.T) {
	// Setup Gin router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	// Setup rate limiter middleware - 5 requests per minute
	router.Use(func(c *gin.Context) {
		// Mock a user ID for testing
		c.Set("user_id", uint(1))
		c.Next()
	})
	router.Use(middleware.RateLimit(5))
	
	// Add a test endpoint
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "success")
	})

	// Test within capacity
	for i := 0; i < 10; i++ {
		req, _ := http.NewRequest("GET", "/test", nil)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
		
		// First 10 requests should succeed because our queue capacity is double the rate limit
		assert.Equal(t, http.StatusOK, resp.Code)
	}
	
	// 11th request should fail as queue is full
	req, _ := http.NewRequest("GET", "/test", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusTooManyRequests, resp.Code)
	
	// Wait for some requests to leak out
	time.Sleep(2 * time.Second)
	
	// Now we should be able to make at least one request
	req, _ = http.NewRequest("GET", "/test", nil)
	resp = httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusOK, resp.Code)
}