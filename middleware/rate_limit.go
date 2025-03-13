package middleware

import (
	"container/list"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// LeakyBucket implements a leaky bucket rate limiter.
// It queues requests and processes them at a fixed rate, dropping excess requests if the queue overflows.
type LeakyBucket struct {
	requestRate float64       // Rate at which requests are processed (requests per second)
	capacity    int           // Maximum number of requests in queue
	queue       *list.List    // Queue of pending requests
	lastDrip    time.Time     // Time of last request processing
	mu          sync.Mutex    // Mutex for thread safety
	processing  bool          // Flag to track if the bucket is currently processing
	doneCh      chan struct{} // Channel to signal done processing
}

// NewLeakyBucket creates a new LeakyBucket rate limiter.
func NewLeakyBucket(requestsPerMinute int, queueCapacity int) *LeakyBucket {
	requestsPerSecond := float64(requestsPerMinute) / 60.0
	return &LeakyBucket{
		requestRate: requestsPerSecond,
		capacity:    queueCapacity,
		queue:       list.New(),
		lastDrip:    time.Now(),
		doneCh:      make(chan struct{}),
	}
}

// Add attempts to add a request to the queue.
// Returns true if the request was added, false if dropped due to overflow.
func (lb *LeakyBucket) Add() bool {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	// If queue is at capacity, drop the request
	if lb.queue.Len() >= lb.capacity {
		return false
	}

	// Add request to queue
	lb.queue.PushBack(time.Now())

	// Start processing if not already processing
	if !lb.processing {
		lb.processing = true
		go lb.processQueue()
	}

	return true
}

// processQueue continually processes queued requests at the configured rate.
func (lb *LeakyBucket) processQueue() {
	// Calculate interval between processing requests (in milliseconds)
	var interval time.Duration
	if lb.requestRate <= 0 {
		interval = time.Second // Default to 1 per second if rate is too low
	} else {
		interval = time.Duration(1000 / lb.requestRate) * time.Millisecond
	}
	
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		<-ticker.C

		lb.mu.Lock()
		if lb.queue.Len() == 0 {
			lb.processing = false
			lb.mu.Unlock()
			return
		}

		// Process one request
		lb.queue.Remove(lb.queue.Front())
		lb.lastDrip = time.Now()
		lb.mu.Unlock()
	}
}

// Count returns the current number of queued requests.
func (lb *LeakyBucket) Count() int {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	return lb.queue.Len()
}

var (
	limiterMap = make(map[uint]*LeakyBucket)
	limiterMu  sync.Mutex
)

func getLeakyBucket(userID uint, requestsPerMinute int) *LeakyBucket {
	limiterMu.Lock()
	defer limiterMu.Unlock()

	limiter, exists := limiterMap[userID]
	if !exists {
		// Default queue capacity is set to 2 minutes worth of requests
		queueCapacity := requestsPerMinute * 2
		limiter = NewLeakyBucket(requestsPerMinute, queueCapacity)
		limiterMap[userID] = limiter
	}

	return limiter
}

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

		limiter := getLeakyBucket(userID, requestsPerMinute)
		if !limiter.Add() {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded, queue is full"})
			c.Abort()
			return
		}

		c.Next()
	}
}
