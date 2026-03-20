package middleware

import "oidc-server/internal/service"

type Middleware struct {
	auth *service.AuthService
}

func New(auth *service.AuthService) *Middleware {
	return &Middleware{auth: auth}
}
