package tests

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"scream_server/middleware"
)

func TestLeakyBucketRateLimiter(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create a test router with rate limiting middleware
	router := gin.New()
	router.Use(func(c *gin.Context) {
		// Simulate auth middleware setting user_id
		c.Set("user_id", uint(1))
		c.Next()
	})
	router.Use(middleware.RateLimit(10)) // 10 requests per minute

	// Define a test endpoint
	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Test normal request flow (first requests should succeed)
	for i := 0; i < 10; i++ {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	// Test overflow of queue (create 30 concurrent requests, which exceeds capacity)
	// We expect some to be queued and some to be rejected with 429 status
	var wg sync.WaitGroup
	var tooManyRequestsCount int
	var okCount int
	var mu sync.Mutex

	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", "/test", nil)
			router.ServeHTTP(w, req)

			mu.Lock()
			defer mu.Unlock()
			if w.Code == http.StatusTooManyRequests {
				tooManyRequestsCount++
			} else if w.Code == http.StatusOK {
				okCount++
			}
		}()
	}
	wg.Wait()

	// We should have some successful requests and some rejected due to queue overflow
	t.Logf("OK responses: %d, TooManyRequests responses: %d", okCount, tooManyRequestsCount)
	assert.True(t, okCount > 0, "Should have some successful requests")
	assert.True(t, tooManyRequestsCount > 0, "Should have some rejected requests")

	// Test that requests eventually drain
	// Since we're using a rate of 10 per minute (1 every 6 seconds), 
	// we need to wait long enough for the bucket to drain
	drainTime := 6 * time.Second // Time for at least one request to be processed
	t.Logf("Waiting %v for bucket to drain...", drainTime)
	time.Sleep(drainTime)

	// Now we should be able to make more requests
	// Note: if the test is still failing, we might need to wait longer
	// for the queue to process requests at the configured rate
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		// If still getting rate limited, wait a bit longer and try again
		t.Logf("Still rate limited, waiting longer...")
		time.Sleep(drainTime)
		
		w = httptest.NewRecorder()
		req, _ = http.NewRequest("GET", "/test", nil)
		router.ServeHTTP(w, req)
	}
	
	assert.Equal(t, http.StatusOK, w.Code)
}