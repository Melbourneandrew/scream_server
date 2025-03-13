package middleware

import (
	"container/list"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// LeakyBucket implements the leaky bucket algorithm for rate limiting
type LeakyBucket struct {
	rate       float64    // rate at which requests are processed (requests per second)
	capacity   int        // maximum queue size
	queue      *list.List // request queue
	lastLeaked time.Time  // last time a request was processed
	mu         sync.Mutex // mutex for thread safety
}

var (
	userBuckets = make(map[uint]*LeakyBucket)
	bucketsLock sync.Mutex
)

// NewLeakyBucket creates a new leaky bucket rate limiter
func NewLeakyBucket(requestsPerMinute int, queueCapacity int) *LeakyBucket {
	return &LeakyBucket{
		rate:       float64(requestsPerMinute) / 60.0, // convert to requests per second
		capacity:   queueCapacity,
		queue:      list.New(),
		lastLeaked: time.Now(),
	}
}

// getLeakyBucket gets or creates a leaky bucket for a specific user
func getLeakyBucket(userID uint, requestsPerMinute int) *LeakyBucket {
	bucketsLock.Lock()
	defer bucketsLock.Unlock()

	bucket, exists := userBuckets[userID]
	if !exists {
		// Queue capacity is set to twice the requests per minute
		bucket = NewLeakyBucket(requestsPerMinute, requestsPerMinute*2)
		userBuckets[userID] = bucket
	}

	return bucket
}

// Add attempts to add a request to the bucket
// Returns true if the request was added, false if the bucket is full
func (lb *LeakyBucket) Add() bool {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	// Process leaky bucket algorithm
	now := time.Now()
	elapsed := now.Sub(lb.lastLeaked).Seconds()
	lb.lastLeaked = now

	// Calculate how many requests should be processed based on the elapsed time
	toLeakCount := int(elapsed * lb.rate)

	// Remove processed requests from queue
	for i := 0; i < toLeakCount && lb.queue.Len() > 0; i++ {
		lb.queue.Remove(lb.queue.Front())
	}

	// Check if bucket is full
	if lb.queue.Len() >= lb.capacity {
		return false
	}

	// Add request to queue
	lb.queue.PushBack(time.Now())
	return true
}

// RateLimit is a middleware function that applies rate limiting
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
		if !bucket.Add() {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
			c.Abort()
			return
		}

		c.Next()
	}
}
