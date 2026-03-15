package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"
)

type nonceEntry struct {
	expiresAt time.Time
}

type AntiReplay struct {
	mu     sync.RWMutex
	nonces map[string]nonceEntry
	window time.Duration
}

func NewAntiReplay(window time.Duration) *AntiReplay {
	ar := &AntiReplay{
		nonces: make(map[string]nonceEntry),
		window: window,
	}
	go ar.cleanup()
	return ar
}

func (ar *AntiReplay) cleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		ar.mu.Lock()
		now := time.Now()
		for k, v := range ar.nonces {
			if now.After(v.expiresAt) {
				delete(ar.nonces, k)
			}
		}
		ar.mu.Unlock()
	}
}

func (ar *AntiReplay) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only apply to mutating requests
		if r.Method == "GET" || r.Method == "HEAD" || r.Method == "OPTIONS" {
			next.ServeHTTP(w, r)
			return
		}

		ts := r.Header.Get("X-Timestamp")
		nonce := r.Header.Get("X-Nonce")

		// If headers not present, skip (backwards compat)
		if ts == "" || nonce == "" {
			next.ServeHTTP(w, r)
			return
		}

		// Validate timestamp within window
		tsInt, err := strconv.ParseInt(ts, 10, 64)
		if err != nil {
			http.Error(w, `{"error":"invalid timestamp"}`, http.StatusBadRequest)
			return
		}

		reqTime := time.Unix(tsInt, 0)
		if time.Since(reqTime).Abs() > ar.window {
			http.Error(w, `{"error":"request expired"}`, http.StatusForbidden)
			return
		}

		// Check nonce uniqueness
		ar.mu.Lock()
		if _, exists := ar.nonces[nonce]; exists {
			ar.mu.Unlock()
			http.Error(w, `{"error":"replay detected"}`, http.StatusForbidden)
			return
		}
		ar.nonces[nonce] = nonceEntry{expiresAt: time.Now().Add(ar.window)}
		ar.mu.Unlock()

		next.ServeHTTP(w, r)
	})
}
