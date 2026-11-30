package httpapi

import (
	"net/http"
	"strings"
	"sync"

	"golang.org/x/time/rate"
)

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

func requireAuth(token string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !authorized(r, token) {
				writeError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func authorized(r *http.Request, expected string) bool {
	if expected == "" {
		return false
	}
	if key := r.Header.Get("X-API-Key"); key != "" && key == expected {
		return true
	}
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		got := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		return got == expected
	}
	return false
}

// tokenRateLimiter is a single shared bucket for the process MVP token
// (SPEC-30-05: auth first, then rate limit). Multi-tenant keys → map later.
type tokenRateLimiter struct {
	rps   rate.Limit
	burst int
	mu    sync.Mutex
	lim   *rate.Limiter
}

func newTokenRateLimiter(rps float64, burst int) *tokenRateLimiter {
	if burst < 1 {
		burst = 1
	}
	return &tokenRateLimiter{
		rps:   rate.Limit(rps),
		burst: burst,
		lim:   rate.NewLimiter(rate.Limit(rps), burst),
	}
}

func (t *tokenRateLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.mu.Lock()
		ok := t.lim.Allow()
		t.mu.Unlock()
		if !ok {
			w.Header().Set("Retry-After", "1")
			writeError(w, http.StatusTooManyRequests, "rate limit exceeded", "rate_limited")
			return
		}
		next.ServeHTTP(w, r)
	})
}
