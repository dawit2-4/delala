package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/presentation/common"
)

// SecurityHeaders sets conservative response headers on every response.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("X-XSS-Protection", "0")
		c.Header("Cross-Origin-Resource-Policy", "same-site")
		c.Next()
	}
}

// BodyLimit caps request bodies: 1 MiB for JSON, larger for multipart
// uploads (the file itself is additionally capped in the service layer).
func BodyLimit() gin.HandlerFunc {
	const jsonLimit = 1 << 20
	const multipartLimit = 11 << 20
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			limit := int64(jsonLimit)
			if strings.HasPrefix(c.GetHeader("Content-Type"), "multipart/form-data") {
				limit = multipartLimit
			}
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}

type rateBucket struct {
	tokens   float64
	lastSeen time.Time
}

// RateLimiter is a simple in-memory per-IP token bucket. It is per-instance
// (documented): behind multiple replicas each instance limits separately.
type RateLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*rateBucket
	capacity float64
	refill   float64 // tokens per second
}

func NewRateLimiter(requests int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		buckets:  make(map[string]*rateBucket),
		capacity: float64(requests),
		refill:   float64(requests) / window.Seconds(),
	}
}

func (l *RateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	bucket, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) > 10000 {
			l.prune(now)
		}
		bucket = &rateBucket{tokens: l.capacity, lastSeen: now}
		l.buckets[key] = bucket
	}
	elapsed := now.Sub(bucket.lastSeen).Seconds()
	bucket.tokens += elapsed * l.refill
	if bucket.tokens > l.capacity {
		bucket.tokens = l.capacity
	}
	bucket.lastSeen = now
	if bucket.tokens < 1 {
		return false
	}
	bucket.tokens--
	return true
}

func (l *RateLimiter) prune(now time.Time) {
	for key, bucket := range l.buckets {
		if now.Sub(bucket.lastSeen) > 10*time.Minute {
			delete(l.buckets, key)
		}
	}
}

// Middleware limits by client IP + route path.
func (l *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !l.allow(c.ClientIP() + "|" + c.FullPath()) {
			c.JSON(http.StatusTooManyRequests, dtos.ErrorResponse{
				Success:   false,
				Message:   "Too many requests, please try again later",
				ErrorCode: common.StringPtr("RATE_LIMITED"),
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
