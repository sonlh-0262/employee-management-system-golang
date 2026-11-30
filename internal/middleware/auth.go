package middleware

import (
	"net/http"

	"employee-management-system/internal/utils"
)

var users = map[string]string{
	"admin": "admin123",
	"user":  "user123",
}

func BasicAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username, password, ok := r.BasicAuth()
		expected, exists := users[username]

		if !ok || !exists || expected != password {
			w.Header().Set("WWW-Authenticate", `Basic realm="employee-management"`)
			utils.WriteError(w, utils.NewAppError(http.StatusUnauthorized, "Unauthorized"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
