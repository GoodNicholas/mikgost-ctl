package middleware

import (
	"net/http"
	"strings"
)

// Role hierarchy: admin > operator > auditor > api
var roleLevel = map[string]int{
	"admin":    4,
	"operator": 3,
	"auditor":  2,
	"api":      1,
}

func RequireRole(minRole string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := r.Context().Value(RoleKey).(string)
			if !ok || role == "" {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "no role in context"})
				return
			}

			userLevel, exists := roleLevel[role]
			if !exists {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "unknown role"})
				return
			}
			requiredLevel, exists := roleLevel[minRole]
			if !exists {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "invalid required role"})
				return
			}

			if userLevel < requiredLevel {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient permissions"})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func RequireAdmin(next http.Handler) http.Handler {
	return RequireRole("admin")(next)
}

func GetUserID(r *http.Request) string {
	if v, ok := r.Context().Value(UserIDKey).(string); ok {
		return v
	}
	return ""
}

func GetUsername(r *http.Request) string {
	if v, ok := r.Context().Value(UsernameKey).(string); ok {
		return v
	}
	return ""
}

func GetRole(r *http.Request) string {
	if v, ok := r.Context().Value(RoleKey).(string); ok {
		return v
	}
	return ""
}

func GetClientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		return strings.SplitN(forwarded, ",", 2)[0]
	}
	return strings.SplitN(r.RemoteAddr, ":", 2)[0]
}
