package middleware

import (
	"context"
	"errors"
	"net/http"
	"oidc-server/internal/domain"
	"oidc-server/internal/handler"
	"strings"
)

type contextKey string

const userContextKey contextKey = "user_claims"

func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token == "" {
			handler.Error(w, "auth required: no token provided", http.StatusUnauthorized)
			return
		}
		token = strings.TrimPrefix(token, "Bearer ")

		user, err := m.auth.GetUser(r.Context(), domain.Token(token))
		if errors.Is(err, domain.TokenExpiredError) {
			handler.Error(w, "access token expired", http.StatusUnauthorized)
		} else if errors.Is(err, domain.InvalidTokenError) {
			handler.Error(w, "invalid access token", http.StatusUnauthorized)
		} else if err != nil {
			handler.Error(w, "unauthorized", http.StatusUnauthorized)
		}
		if err != nil {
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
