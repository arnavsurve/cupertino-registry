package main

import (
	"net/http"
	"strings"
)

type AuthMiddleware struct {
	adminAPIKey string
}

func NewAuthMiddleware(adminAPIKey string) *AuthMiddleware {
	return &AuthMiddleware{
		adminAPIKey: adminAPIKey,
	}
}

func (auth *AuthMiddleware) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if auth.adminAPIKey == "" {
			writeErrorResponse(w, http.StatusServiceUnavailable, "Admin API key not configured")
			return
		}

		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			authHeader := r.Header.Get("Authorization")
			if after, ok := strings.CutPrefix(authHeader, "Bearer "); ok {
				apiKey = after
			}
		}

		if apiKey == "" {
			writeErrorResponse(w, http.StatusUnauthorized, "API key required")
			return
		}

		if apiKey != auth.adminAPIKey {
			writeErrorResponse(w, http.StatusUnauthorized, "Invalid API key")
			return
		}

		next(w, r)
	}
}

func (auth *AuthMiddleware) OptionalAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			authHeader := r.Header.Get("Authorization")
			if after, ok := strings.CutPrefix(authHeader, "Bearer "); ok {
				apiKey = after
			}
		}

		if apiKey != "" && apiKey == auth.adminAPIKey {
			r.Header.Set("X-Is-Admin", "true")
		}

		next(w, r)
	}
}

func isAdmin(r *http.Request) bool {
	return r.Header.Get("X-Is-Admin") == "true"
}

