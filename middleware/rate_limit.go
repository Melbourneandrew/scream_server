package middleware

import (
	"container/list"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// LeakyBucket implements a leaky bucket rate limiter
type LeakyBucket struct {
	rate           float64       // rate at which requests leak (requests per second)
	capacity       int           // maximum number of requests that can be queued
	queue          *list.List    // queue of request timestamps
	lastLeakTime   time.Time     // time of last leak
	mutex          sync.Mutex    // mutex for thread safety
}

// NewLeakyBucket creates a new leaky bucket rate limiter
func NewLeakyBucket(requestsPerMinute int, queueCapacity int) *LeakyBucket {
	return &LeakyBucket{
		rate:         float64(requestsPerMinute) / 60.0, // convert to requests per second
		capacity:     queueCapacity,
		queue:        list.New(),
		lastLeakTime: time.Now(),
	}
}

// Allow checks if a request should be allowed based on the leaky bucket algorithm
func (lb *LeakyBucket) Allow() bool {
	lb.mutex.Lock()
	defer lb.mutex.Unlock()

	now := time.Now()
	
	// Calculate how many requests should have leaked since the last leak time
	elapsed := now.Sub(lb.lastLeakTime).Seconds()
	leakedRequests := int(elapsed * lb.rate)
	
	// Remove leaked requests from the queue
	for i := 0; i < leakedRequests && lb.queue.Len() > 0; i++ {
		lb.queue.Remove(lb.queue.Front())
	}
	
	// Update the last leak time
	if leakedRequests > 0 {
		// Only update if we actually leaked something to maintain precision
		lb.lastLeakTime = now
	}
	
	// Check if the queue has capacity for a new request
	if lb.queue.Len() < lb.capacity {
		// Add the request to the queue
		lb.queue.PushBack(now)
		return true
	}
	
	// Queue is full, reject the request
	return false
}

var (
	// Map to store limiters for each user
	bucketMap = make(map[uint]*LeakyBucket)
	mu        sync.Mutex
)

// getLeakyBucket gets or creates a leaky bucket for a user
func getLeakyBucket(userID uint, requestsPerMinute int) *LeakyBucket {
	mu.Lock()
	defer mu.Unlock()

	bucket, exists := bucketMap[userID]
	if !exists {
		// Queue capacity set to double the requests per minute to allow for some bursting
		queueCapacity := requestsPerMinute * 2
		bucket = NewLeakyBucket(requestsPerMinute, queueCapacity)
		bucketMap[userID] = bucket
	}

	return bucket
}

// RateLimit implements a leaky bucket rate limiter middleware for Gin
func RateLimit(requestsPerMinute int) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDRaw, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User ID not found"})
			c.Abort()
			return
		}

		userID, ok := userIDRaw.(uint)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID type"})
			c.Abort()
			return
		}

		bucket := getLeakyBucket(userID, requestsPerMinute)
		if !bucket.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
			c.Abort()
			return
		}

		c.Next()
	}
}
