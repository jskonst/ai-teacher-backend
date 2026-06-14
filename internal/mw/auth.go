package mw

import (
	"net/http"
	"os"
)

func AdminAuth(adminToken string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := r.Header.Get("X-Admin-Token")
			expectedToken := adminToken
			if expectedToken == "" {
				expectedToken = os.Getenv("ADMIN_TOKEN")
			}

			if expectedToken == "" {
				next.ServeHTTP(w, r)
				return
			}

			if token != expectedToken {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
