package api

import (
	"context"
	"testing"
	"time"
)

func TestRateLimiterInMemoryFallback(t *testing.T) {
	rl := NewRateLimiter(nil)
	ctx := context.Background()

	for i := 1; i <= 3; i++ {
		allowed, _ := rl.Allow(ctx, "test:ip1", 3, 200*time.Millisecond)
		if !allowed {
			t.Fatalf("request %d should be allowed", i)
		}
	}

	if allowed, _ := rl.Allow(ctx, "test:ip1", 3, 200*time.Millisecond); allowed {
		t.Fatalf("4th request should be rejected")
	}

	// After window expires, requests should be allowed again
	time.Sleep(220 * time.Millisecond)
	if allowed, _ := rl.Allow(ctx, "test:ip1", 3, 200*time.Millisecond); !allowed {
		t.Fatalf("request after window reset should be allowed")
	}
}
