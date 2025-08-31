package ratelimit

import (
	"math"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimit returns a Gin middleware implementing a per-IP token bucket.
// rate = tokens per second (e.g., 2.0 ≈ 120 req/min)
// burst = max bucket size to allow short bursts.
// If pathPrefix is non-empty, the limiter only applies to requests whose
// path starts with that prefix (e.g., "/api/v1").
func RateLimit(rate, burst float64, pathPrefix string) gin.HandlerFunc {
	type bucket struct {
		tokens float64
		last   time.Time
	}

	var (
		mu      sync.Mutex
		buckets = map[string]*bucket{}
	)

	return func(c *gin.Context) {
		if pathPrefix != "" && !strings.HasPrefix(c.Request.URL.Path, pathPrefix) {
			c.Next()
			return
		}

		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		b, ok := buckets[ip]
		if !ok {
			b = &bucket{tokens: burst, last: now}
			buckets[ip] = b
		}
		// refill
		dt := now.Sub(b.last).Seconds()
		b.tokens = math.Min(burst, b.tokens+dt*rate)
		b.last = now

		if b.tokens < 1 {
			mu.Unlock()
			c.Header("Retry-After", "1")
			c.AbortWithStatus(429)
			return
		}
		b.tokens -= 1
		mu.Unlock()
		c.Next()
	}
}
