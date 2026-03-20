package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"test-client/internal/config"
	"test-client/internal/handler"
	"test-client/internal/oidc"
	"test-client/internal/seed"
	"test-client/internal/session"
)

func main() {
	cfg := config.New()

	if err := seed.Run(cfg); err != nil {
		log.Fatalf("seed failed: %v", err)
	}

	oidcClient := oidc.NewClient(cfg)
	sessions := session.NewStore()
	h := handler.New(oidcClient, sessions)

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/api/auth/url", h.AuthURL)
	r.Get("/callback", h.Callback)
	r.Get("/api/me", h.Me)
	r.Post("/api/logout", h.Logout)
	r.Get("/*", h.SPA())

	log.Printf("test-client listening on http://localhost:%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatal(err)
	}
}
