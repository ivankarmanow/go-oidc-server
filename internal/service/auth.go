package service

import (
	"context"
	"errors"
	"fmt"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"
	"oidc-server/internal/port"
	"oidc-server/internal/port/repo"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type AuthService struct {
	RefreshRepo    repo.RefreshTokenRepo
	UserRepo       repo.UserRepo
	Jwt            port.TokenManager
	AccessTokenTTL time.Duration
}

func (s *AuthService) Auth(ctx context.Context, email string, password string) (*dto.AuthResult, error) {
	user, err := s.UserRepo.GetByEmail(ctx, email)
	if errors.Is(err, domain.DBNotFoundError) {
		return nil, fmt.Errorf("user with email %s not found", email)
	}
	if err != nil {
		return nil, fmt.Errorf("error in user authorization: %v", err)
	}
	if user.Password != password {
		return nil, fmt.Errorf("invalid password")
	}
	return s.issueTokens(ctx, user)
}

func (s *AuthService) GetUser(ctx context.Context, accessToken domain.Token) (*domain.TokenClaims, error) {
	claims, err := s.Jwt.Parse(accessToken)
	if err != nil {
		return nil, err
	}
	if claims.Type != domain.TokenTypeAccess {
		return nil, domain.InvalidTokenError
	}
	return claims, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken domain.Token) (*dto.AuthResult, error) {
	claims, err := s.Jwt.Parse(refreshToken)
	if err != nil {
		return nil, err
	}
	if claims.Type != domain.TokenTypeRefresh {
		return nil, domain.InvalidTokenError
	}

	record, err := s.RefreshRepo.GetByToken(ctx, claims.ID)
	if errors.Is(err, domain.DBNotFoundError) {
		return nil, fmt.Errorf("refresh token not found")
	}
	if err != nil {
		return nil, fmt.Errorf("error getting refresh token: %v", err)
	}
	if record.Used {
		return nil, fmt.Errorf("refresh token already used")
	}
	if record.Revoked {
		return nil, fmt.Errorf("refresh token revoked")
	}

	if err := s.RefreshRepo.Expire(ctx, record.Id); err != nil {
		return nil, fmt.Errorf("error expiring refresh token: %v", err)
	}

	user, err := s.UserRepo.GetById(ctx, record.UserId)
	if errors.Is(err, domain.DBNotFoundError) {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("error getting user: %v", err)
	}

	return s.issueTokens(ctx, user)
}

func (s *AuthService) issueTokens(ctx context.Context, user *domain.User) (*dto.AuthResult, error) {
	ttl := s.AccessTokenTTL
	if ttl == 0 {
		ttl = 15 * time.Minute
	}
	accessClaims := &domain.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "oidc-server",
			Subject:   strconv.Itoa(user.Id),
			Audience:  []string{"oidc-server"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        uuid.New().String(),
		},
		Type:   domain.TokenTypeAccess,
		Email:  user.Email,
		Name:   user.Name,
		Rights: user.Rights,
	}

	refreshId := uuid.New().String()
	expiresAt := time.Now().Add(30 * 24 * time.Hour)
	refreshClaims := &domain.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "oidc-server",
			Subject:   strconv.Itoa(user.Id),
			Audience:  []string{"oidc-server"},
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        refreshId,
		},
		Type: domain.TokenTypeRefresh,
	}

	_, err := s.RefreshRepo.Create(ctx, &dto.RefreshTokenInput{
		Token:    refreshId,
		UserId:   user.Id,
		ClientId: 0,
		Scope:    []string{},
		Expires:  expiresAt,
	})
	if err != nil {
		return nil, fmt.Errorf("error while save refresh token: %v", err)
	}

	accessToken, err := s.Jwt.NewToken(accessClaims)
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.Jwt.NewToken(refreshClaims)
	if err != nil {
		return nil, err
	}

	return &dto.AuthResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
