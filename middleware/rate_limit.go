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
	capacity    int           // Maximum queue capacity
	leakRate    time.Duration // Time interval between processing requests
	queue       *list.List    // Queue of pending requests
	mu          sync.Mutex    // Mutex to ensure thread safety
	lastLeakTime time.Time    // Last time a request was processed
}

// UserBuckets holds rate limiters for each user
type UserBuckets struct {
	buckets map[uint]*LeakyBucket
	mu      sync.RWMutex
}

var userBuckets = &UserBuckets{
	buckets: make(map[uint]*LeakyBucket),
}

// NewLeakyBucket creates a new leaky bucket rate limiter
func NewLeakyBucket(requestsPerMinute int, queueCapacity int) *LeakyBucket {
	// Calculate leak rate (time between processing each request)
	leakRate := time.Minute / time.Duration(requestsPerMinute)

	return &LeakyBucket{
		capacity:     queueCapacity,
		leakRate:     leakRate,
		queue:        list.New(),
		lastLeakTime: time.Now(),
	}
}

// Add attempts to add a request to the bucket
// Returns true if the request was added, false if the queue is full
func (lb *LeakyBucket) Add(timestamp time.Time) bool {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	// Process any requests that should have leaked since last check
	lb.leak(timestamp)

	// If queue is at capacity, reject the request
	if lb.queue.Len() >= lb.capacity {
		return false
	}

	// Add request to queue
	lb.queue.PushBack(timestamp)
	return true
}

// leak processes requests that should have been processed since lastLeakTime
func (lb *LeakyBucket) leak(now time.Time) {
	elapsed := now.Sub(lb.lastLeakTime)
	leaksCount := int(elapsed / lb.leakRate)

	// Remove the appropriate number of items from the queue
	for i := 0; i < leaksCount && lb.queue.Len() > 0; i++ {
		lb.queue.Remove(lb.queue.Front())
	}

	// Update the last leak time if any leaks occurred
	if leaksCount > 0 {
		// Only advance the time by the amount of actual leaks to maintain precision
		lb.lastLeakTime = lb.lastLeakTime.Add(time.Duration(leaksCount) * lb.leakRate)
	}
}

// getBucket gets or creates a leaky bucket for a user
func (ub *UserBuckets) getBucket(userID uint, requestsPerMinute int) *LeakyBucket {
	ub.mu.RLock()
	bucket, exists := ub.buckets[userID]
	ub.mu.RUnlock()

	if exists {
		return bucket
	}

	// If bucket doesn't exist, create a new one
	ub.mu.Lock()
	defer ub.mu.Unlock()

	// Check again in case another goroutine created it while we were waiting for the write lock
	bucket, exists = ub.buckets[userID]
	if !exists {
		// Create a new bucket with queue capacity twice the requests per minute
		// to allow for some burstiness while maintaining rate
		bucket = NewLeakyBucket(requestsPerMinute, requestsPerMinute*2)
		ub.buckets[userID] = bucket
	}

	return bucket
}

// RateLimit creates a Gin middleware for rate limiting using the leaky bucket algorithm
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

		bucket := userBuckets.getBucket(userID, requestsPerMinute)

		// Try to add the request to the bucket
		if !bucket.Add(time.Now()) {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded, queue full"})
			c.Abort()
			return
		}

		c.Next()
	}
}