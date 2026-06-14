package mw

import (
	"context"
	"net/http"
	"strconv"

	"github.com/jskonst/ai-teacher-backend/internal/service"
)

type contextKey string

const UserIDKey contextKey = "user_id"

func RateLimit(limiter *service.RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userIDStr := r.Header.Get("X-User-ID")
			if userIDStr == "" {
				next.ServeHTTP(w, r)
				return
			}

			userID, err := strconv.ParseInt(userIDStr, 10, 64)
			if err != nil {
				http.Error(w, `{"error":"invalid X-User-ID"}`, http.StatusBadRequest)
				return
			}

			allowed, reason, err := limiter.Check(r.Context(), userID)
			if err != nil {
				http.Error(w, `{"error":"rate limit check failed"}`, http.StatusInternalServerError)
				return
			}
			if !allowed {
				http.Error(w, `{"error":"`+reason+`"}`, http.StatusTooManyRequests)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
