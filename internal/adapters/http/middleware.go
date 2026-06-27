package httpadapter

import (
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/efeertugrul/fileToProject/internal/adapters/auth"
)

func APIKeyMiddleware(apiKeyAuth *auth.APIKeyAuth) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if apiKeyAuth == nil || !apiKeyAuth.Enabled() {
				next.ServeHTTP(w, r)
				return
			}

			apiKey := strings.TrimSpace(r.Header.Get("X-API-Key"))
			if apiKey == "" {
				if bearer := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(strings.ToLower(bearer), "bearer ") {
					apiKey = strings.TrimSpace(bearer[len("Bearer "):])
				}
			}

			if !apiKeyAuth.IsAllowed(apiKey) {
				WriteError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func LoggingMiddleware(logger *log.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if logger != nil {
				logger.Printf("request method=%s path=%s remote=%s", r.Method, r.URL.Path, r.RemoteAddr)
			}
			next.ServeHTTP(w, r)
		})
	}
}

func MaxBodyBytesMiddleware(limit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if limit > 0 {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}
}

type clientWindow struct {
	start   time.Time
	request int
}

func RateLimitMiddleware(requestsPerMinute int) func(http.Handler) http.Handler {
	if requestsPerMinute <= 0 {
		return func(next http.Handler) http.Handler { return next }
	}

	var (
		mu      sync.Mutex
		clients = make(map[string]clientWindow)
	)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := clientKey(r)
			now := time.Now().UTC()
			windowStart := now.Truncate(time.Minute)

			mu.Lock()
			state := clients[key]
			if state.start.IsZero() || !state.start.Equal(windowStart) {
				state = clientWindow{start: windowStart}
			}
			state.request++
			clients[key] = state
			allowed := state.request <= requestsPerMinute
			mu.Unlock()

			if !allowed {
				WriteError(w, http.StatusTooManyRequests, "rate limit exceeded")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func clientKey(r *http.Request) string {
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		return strings.TrimSpace(parts[0])
	}
	return r.RemoteAddr
}
