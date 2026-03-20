package main

import (
	"log"
	"oidc-server/internal/infra"
	"oidc-server/internal/infra/storage/sqlite"
	"oidc-server/internal/middleware"
	"oidc-server/internal/service"

	"oidc-server/internal/config"
	"oidc-server/internal/handler"
	"oidc-server/internal/server"

	"github.com/jmoiron/sqlx"
)

func main() {
	cfg := config.Load()

	db, err := sqlx.Open("sqlite", cfg.DB.DSN)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}

	privateKey, err := infra.LoadOrGenerateKey(cfg.RSAKeyPath)
	if err != nil {
		log.Fatalf("failed to load RSA key: %v", err)
	}

	tokenManager := infra.NewJwtManager(privateKey)

	userStorage := sqlite.NewUserStorage(db)
	clientStorage := sqlite.NewClientStorage(db)
	refreshStorage := sqlite.NewRefreshTokenStorage(db)
	authCodeStorage := sqlite.NewAuthCodeStorage(db)

	clientService := service.ClientService{Repo: clientStorage}
	userService := service.UserService{Repo: userStorage}
	authService := service.AuthService{
		RefreshRepo: refreshStorage,
		UserRepo:    userStorage,
		Jwt:         tokenManager,
	}
	oidcService := service.OIDCService{
		ClientRepo:   clientStorage,
		UserRepo:     userStorage,
		AuthCodeRepo: authCodeStorage,
		RefreshRepo:  refreshStorage,
		Jwt:          tokenManager,
		Issuer:       cfg.Issuer,
	}

	requireAuth := middleware.New(&authService)

	clientHandler := handler.ClientHandler{Srv: &clientService}
	userHandler := handler.UserHandler{Srv: &userService}
	authHandler := handler.AuthHandler{Srv: &authService}
	resourceHandler := handler.ResourceHandler{}
	oidcHandler, err := handler.NewOIDCHandler(&oidcService, cfg.Issuer, tokenManager.PublicKey())
	if err != nil {
		log.Fatalf("failed to create OIDC handler: %v", err)
	}

	srv := server.New(cfg)

	srv.Client = &clientHandler
	srv.User = &userHandler
	srv.Auth = &authHandler
	srv.Mw = requireAuth
	srv.Resource = &resourceHandler
	srv.OIDC = oidcHandler

	if err := srv.Run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
