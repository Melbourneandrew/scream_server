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
	rate           float64       // rate at which requests are processed (requests per second)
	capacity       int           // maximum queue size
	queue          *list.List    // queue of pending requests
	lastProcessed  time.Time     // time when last request was processed
	mu             sync.Mutex    // mutex for thread safety
	processingChan chan struct{} // channel to signal processing
	stopChan       chan struct{} // channel to signal stop
}

// NewLeakyBucket creates a new leaky bucket rate limiter
func NewLeakyBucket(requestsPerMinute int, queueCapacity int) *LeakyBucket {
	rate := float64(requestsPerMinute) / 60.0 // convert to requests per second
	bucket := &LeakyBucket{
		rate:           rate,
		capacity:       queueCapacity,
		queue:          list.New(),
		lastProcessed:  time.Now(),
		processingChan: make(chan struct{}, 1),
		stopChan:       make(chan struct{}),
	}

	// Start the processing goroutine
	go bucket.process()

	return bucket
}

// process continuously processes the queue at the specified rate
func (lb *LeakyBucket) process() {
	ticker := time.NewTicker(time.Millisecond * 100) // check queue every 100ms
	defer ticker.Stop()

	for {
		select {
		case <-lb.stopChan:
			return
		case <-ticker.C:
			lb.processQueue()
		case <-lb.processingChan:
			lb.processQueue()
		}
	}
}

// processQueue processes pending requests from the queue
func (lb *LeakyBucket) processQueue() {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(lb.lastProcessed).Seconds()
	requestsToProcess := int(elapsed * lb.rate)

	if requestsToProcess > 0 && lb.queue.Len() > 0 {
		// Process up to requestsToProcess items from the queue
		for i := 0; i < requestsToProcess && lb.queue.Len() > 0; i++ {
			elem := lb.queue.Front()
			if elem == nil {
				break
			}
			lb.queue.Remove(elem)

			// Get the channel from the list element and signal that it can proceed
			ch, ok := elem.Value.(chan bool)
			if ok {
				ch <- true
			}
		}
		lb.lastProcessed = now
	}
}

// Allow checks if a request is allowed to proceed
// It returns a channel that will receive a value when the request can proceed
// If the queue is full, it returns nil to indicate the request should be dropped
func (lb *LeakyBucket) Allow() chan bool {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	// Check if queue is full
	if lb.queue.Len() >= lb.capacity {
		return nil // Queue is full, drop the request
	}

	// Create a channel for this request
	ch := make(chan bool, 1)

	// If queue is empty and enough time has passed, process immediately
	if lb.queue.Len() == 0 {
		now := time.Now()
		elapsed := now.Sub(lb.lastProcessed).Seconds()
		if elapsed >= 1.0/lb.rate {
			lb.lastProcessed = now
			ch <- true
			return ch
		}
	}

	// Add to queue and signal processing
	lb.queue.PushBack(ch)
	select {
	case lb.processingChan <- struct{}{}:
	default:
	}

	return ch
}

// Stop stops the processing goroutine
func (lb *LeakyBucket) Stop() {
	close(lb.stopChan)
}

var (
	limiterMap = make(map[uint]*LeakyBucket)
	mu         sync.Mutex
)

// getRateLimiter returns a leaky bucket rate limiter for the specified user
func getRateLimiter(userID uint, requestsPerMinute int) *LeakyBucket {
	mu.Lock()
	defer mu.Unlock()

	limiter, exists := limiterMap[userID]
	if !exists {
		// Create a new limiter with queue capacity of 2 * requestsPerMinute
		queueCapacity := 2 * requestsPerMinute
		limiter = NewLeakyBucket(requestsPerMinute, queueCapacity)
		limiterMap[userID] = limiter
	}

	return limiter
}

// RateLimit returns a Gin middleware function that implements leaky bucket rate limiting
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

		limiter := getRateLimiter(userID, requestsPerMinute)
		ch := limiter.Allow()

		if ch == nil {
			// Queue is full, reject the request
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded, queue full"})
			c.Abort()
			return
		}

		// Wait for the request to be processed
		select {
		case <-ch:
			// Request is allowed to proceed
			c.Next()
		case <-time.After(5 * time.Second):
			// Request timed out waiting in the queue
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Request timed out in rate limit queue"})
			c.Abort()
		}
	}
}
