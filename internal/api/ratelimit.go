package api

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type RateLimiter struct {
	Redis *redis.Client

	mu       sync.Mutex
	inMemory map[string]*memBucket
}

type memBucket struct {
	count     int
	expiresAt time.Time
}

func NewRateLimiter(redisClient *redis.Client) *RateLimiter {
	return &RateLimiter{
		Redis:    redisClient,
		inMemory: make(map[string]*memBucket),
	}
}

// Allow checks whether key is within limit requests per window.
// Uses Redis INCR+EXPIRE when available, falling back to an in-memory fixed window.
func (rl *RateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, int) {
	if rl.Redis != nil {
		count, err := rl.Redis.Incr(ctx, key).Result()
		if err == nil {
			if count == 1 {
				rl.Redis.Expire(ctx, key, window)
			}
			remaining := limit - int(count)
			if remaining < 0 {
				remaining = 0
			}
			return int(count) <= limit, remaining
		}
	}

	// Fallback: thread-safe in-memory bucket
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	b, exists := rl.inMemory[key]
	if !exists || now.After(b.expiresAt) {
		rl.inMemory[key] = &memBucket{
			count:     1,
			expiresAt: now.Add(window),
		}
		return true, limit - 1
	}

	b.count++
	remaining := limit - b.count
	if remaining < 0 {
		remaining = 0
	}
	return b.count <= limit, remaining
}

// Middleware creates a Gin rate-limiting middleware scoped by prefix + client IP (or userID if authenticated).
func (rl *RateLimiter) Middleware(prefix string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		identifier := c.ClientIP()
		if uid, exists := c.Get("userID"); exists {
			identifier = fmt.Sprintf("u:%v", uid)
		}
		key := fmt.Sprintf("rl:%s:%s", prefix, identifier)

		allowed, remaining := rl.Allow(c.Request.Context(), key, limit, window)
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

		if !allowed {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Too many requests. Please wait a moment and try again.",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
