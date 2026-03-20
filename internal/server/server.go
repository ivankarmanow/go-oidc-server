package server

import (
	"context"
	"log"
	"net/http"
	"oidc-server/internal/middleware"
	"time"

	"oidc-server/internal/config"
	"oidc-server/internal/handler"
)

type Server struct {
	cfg      *config.Config
	http     *http.Server
	Mw       *middleware.Middleware
	Client   *handler.ClientHandler
	User     *handler.UserHandler
	Auth     *handler.AuthHandler
	Resource *handler.ResourceHandler
	OIDC     *handler.OIDCHandler
}

func New(cfg *config.Config) *Server {
	s := &Server{
		cfg: cfg,
	}

	s.http = &http.Server{
		Addr:         cfg.Server.Addr(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return s
}

func (s *Server) Run() error {
	log.Printf("starting server on %s", s.cfg.Server.Addr())
	s.http.Handler = s.routes()
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}
