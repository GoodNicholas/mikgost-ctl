package middleware

import (
	"net/http"
	"sync"
	"time"
)

type rateLimiter struct {
	mu       sync.Mutex
	clients  map[string]*clientRate
	rate     int
	window   time.Duration
}

type clientRate struct {
	count    int
	windowStart time.Time
}

func NewRateLimiter(rate int, window time.Duration) func(http.Handler) http.Handler {
	rl := &rateLimiter{
		clients: make(map[string]*clientRate),
		rate:    rate,
		window:  window,
	}

	// Cleanup goroutine
	go func() {
		for {
			time.Sleep(window)
			rl.mu.Lock()
			now := time.Now()
			for ip, c := range rl.clients {
				if now.Sub(c.windowStart) > window*2 {
					delete(rl.clients, ip)
				}
			}
			rl.mu.Unlock()
		}
	}()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := GetClientIP(r)

			rl.mu.Lock()
			c, exists := rl.clients[ip]
			now := time.Now()
			if !exists || now.Sub(c.windowStart) > rl.window {
				rl.clients[ip] = &clientRate{count: 1, windowStart: now}
				rl.mu.Unlock()
				next.ServeHTTP(w, r)
				return
			}
			c.count++
			if c.count > rl.rate {
				rl.mu.Unlock()
				w.Header().Set("Retry-After", "10")
				writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate limit exceeded"})
				return
			}
			rl.mu.Unlock()
			next.ServeHTTP(w, r)
		})
	}
}
