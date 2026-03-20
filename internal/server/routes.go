package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) routes() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/client", func(r chi.Router) {
		// r.Use(s.Mw.RequireAuth)
		s.Client.Register(r)
	})
	r.Route("/user", func(r chi.Router) {
		s.User.Register(r)
	})
	r.Route("/auth", func(r chi.Router) {
		s.Auth.Register(r)
	})
	r.Route("/resource", func(r chi.Router) {
		s.Resource.RequireAuth = s.Mw.RequireAuth
		s.Resource.Register(r)
	})
	r.Route("/authorize", func(r chi.Router) {
		s.OIDC.Register(r)
	})
	r.Post("/token", s.OIDC.Token)
	r.Get("/.well-known/openid-configuration", s.OIDC.Discovery)
	r.Get("/.well-known/jwks.json", s.OIDC.JWKS)
	r.Get("/userinfo", s.OIDC.UserInfo)

	return r
}
