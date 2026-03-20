package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"
	"oidc-server/internal/infra"
	"oidc-server/internal/port"
	"oidc-server/internal/port/repo"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type AuthorizeParams struct {
	ClientId     string
	RedirectUri  string
	ResponseType string
	Scope        string
	State        string
	Nonce        string
}

type OIDCError struct {
	Code        string
	Description string
}

func (e *OIDCError) Error() string { return e.Description }

func oidcErr(code, description string) *OIDCError {
	return &OIDCError{Code: code, Description: description}
}

type OIDCService struct {
	ClientRepo   repo.ClientRepo
	UserRepo     repo.UserRepo
	AuthCodeRepo repo.AuthCodeRepo
	RefreshRepo  repo.RefreshTokenRepo
	Jwt          port.TokenManager
	Issuer       string
}

type OIDCTokenResult struct {
	AccessToken  domain.Token
	IDToken      domain.Token
	RefreshToken domain.Token
	ExpiresIn    int
}

type TokenRequest struct {
	GrantType    string
	ClientId     string
	ClientSecret string
	Code         string
	RedirectUri  string
	RefreshToken string
}

func (s *OIDCService) ValidateClient(ctx context.Context, params AuthorizeParams) (*domain.Client, error) {
	if params.ResponseType != "code" {
		return nil, fmt.Errorf("unsupported response_type %q, only \"code\" is supported", params.ResponseType)
	}
	if params.ClientId == "" {
		return nil, fmt.Errorf("missing client_id")
	}
	if params.RedirectUri == "" {
		return nil, fmt.Errorf("missing redirect_uri")
	}

	client, err := s.ClientRepo.GetByClientId(ctx, params.ClientId)
	if errors.Is(err, domain.DBNotFoundError) {
		return nil, fmt.Errorf("unknown client_id")
	}
	if err != nil {
		return nil, fmt.Errorf("client lookup: %w", err)
	}

	allowed := false
	for _, u := range client.RedirectUrls {
		if u == params.RedirectUri {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil, fmt.Errorf("redirect_uri not registered for this client")
	}

	return client, nil
}

func (s *OIDCService) Authorize(ctx context.Context, params AuthorizeParams, email, password string) (string, error) {
	client, err := s.ValidateClient(ctx, params)
	if err != nil {
		return "", err
	}

	user, err := s.UserRepo.GetByEmail(ctx, email)
	if errors.Is(err, domain.DBNotFoundError) {
		return "", fmt.Errorf("invalid credentials")
	}
	if err != nil {
		return "", fmt.Errorf("user lookup: %w", err)
	}
	if user.Password != password {
		return "", fmt.Errorf("invalid credentials")
	}

	code := infra.RandomHexString(16)

	scope := strings.ReplaceAll(strings.TrimSpace(params.Scope), " ", ";")

	_, err = s.AuthCodeRepo.Create(ctx, &dto.AuthCodeInput{
		Code:        code,
		ClientId:    client.Id,
		UserId:      user.Id,
		RedirectUri: params.RedirectUri,
		Scope:       scope,
		Nonce:       params.Nonce,
		ExpiresAt:   time.Now().Add(10 * time.Minute),
	})
	if err != nil {
		return "", fmt.Errorf("create auth code: %w", err)
	}

	redirectURL, err := url.Parse(params.RedirectUri)
	if err != nil {
		return "", fmt.Errorf("invalid redirect_uri: %w", err)
	}
	q := redirectURL.Query()
	q.Set("code", code)
	if params.State != "" {
		q.Set("state", params.State)
	}
	redirectURL.RawQuery = q.Encode()

	return redirectURL.String(), nil
}

func (s *OIDCService) HandleTokenRequest(ctx context.Context, req TokenRequest) (*OIDCTokenResult, error) {
	switch req.GrantType {
	case "authorization_code":
		return s.exchangeCode(ctx, req)
	case "refresh_token":
		return s.refreshTokenGrant(ctx, req)
	default:
		return nil, oidcErr("unsupported_grant_type", fmt.Sprintf("grant_type %q is not supported", req.GrantType))
	}
}

func (s *OIDCService) authenticateClient(ctx context.Context, clientId, clientSecret string) (*domain.Client, error) {
	client, err := s.ClientRepo.GetByClientId(ctx, clientId)
	if errors.Is(err, domain.DBNotFoundError) {
		return nil, oidcErr("invalid_client", "unknown client_id")
	}
	if err != nil {
		return nil, oidcErr("invalid_client", "client lookup failed")
	}
	if client.ClientSecret != clientSecret {
		return nil, oidcErr("invalid_client", "invalid client_secret")
	}
	return client, nil
}

func (s *OIDCService) exchangeCode(ctx context.Context, req TokenRequest) (*OIDCTokenResult, error) {
	client, err := s.authenticateClient(ctx, req.ClientId, req.ClientSecret)
	if err != nil {
		return nil, err
	}

	authCode, err := s.AuthCodeRepo.GetByCode(ctx, req.Code)
	if errors.Is(err, domain.DBNotFoundError) {
		return nil, oidcErr("invalid_grant", "authorization code not found")
	}
	if err != nil {
		return nil, oidcErr("invalid_grant", "code lookup failed")
	}
	if authCode.Used {
		return nil, oidcErr("invalid_grant", "authorization code already used")
	}
	if time.Now().After(authCode.ExpiresAt.Time) {
		return nil, oidcErr("invalid_grant", "authorization code expired")
	}
	if authCode.ClientId != client.Id {
		return nil, oidcErr("invalid_grant", "code was not issued to this client")
	}
	if authCode.RedirectUri != req.RedirectUri {
		return nil, oidcErr("invalid_grant", "redirect_uri mismatch")
	}

	if err := s.AuthCodeRepo.MarkUsed(ctx, authCode.Id); err != nil {
		return nil, fmt.Errorf("mark code used: %w", err)
	}

	user, err := s.UserRepo.GetById(ctx, authCode.UserId)
	if err != nil {
		return nil, fmt.Errorf("load user: %w", err)
	}

	return s.issueOIDCTokens(ctx, user, client, authCode.Scope, authCode.Nonce)
}

func (s *OIDCService) refreshTokenGrant(ctx context.Context, req TokenRequest) (*OIDCTokenResult, error) {
	client, err := s.authenticateClient(ctx, req.ClientId, req.ClientSecret)
	if err != nil {
		return nil, err
	}

	claims, err := s.Jwt.Parse(domain.Token(req.RefreshToken))
	if errors.Is(err, domain.TokenExpiredError) {
		return nil, oidcErr("invalid_grant", "refresh token expired")
	}
	if err != nil {
		return nil, oidcErr("invalid_grant", "invalid refresh token")
	}
	if claims.Type != domain.TokenTypeRefresh {
		return nil, oidcErr("invalid_grant", "not a refresh token")
	}

	record, err := s.RefreshRepo.GetByToken(ctx, claims.ID)
	if errors.Is(err, domain.DBNotFoundError) {
		return nil, oidcErr("invalid_grant", "refresh token not found")
	}
	if err != nil {
		return nil, oidcErr("invalid_grant", "refresh token lookup failed")
	}
	if record.Used || record.Revoked {
		return nil, oidcErr("invalid_grant", "refresh token already used")
	}
	if record.ClientId != client.Id {
		return nil, oidcErr("invalid_grant", "refresh token was not issued to this client")
	}

	if err := s.RefreshRepo.Expire(ctx, record.Id); err != nil {
		return nil, fmt.Errorf("expire refresh token: %w", err)
	}

	user, err := s.UserRepo.GetById(ctx, record.UserId)
	if err != nil {
		return nil, fmt.Errorf("load user: %w", err)
	}

	return s.issueOIDCTokens(ctx, user, client, record.Scope, "")
}

func (s *OIDCService) issueOIDCTokens(ctx context.Context, user *domain.User, client *domain.Client, scope domain.StringSlice, nonce string) (*OIDCTokenResult, error) {
	const accessTTL = 15 * time.Minute
	now := time.Now()
	issuer := s.Issuer
	if issuer == "" {
		issuer = "oidc-server"
	}

	accessClaims := &domain.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   strconv.Itoa(user.Id),
			Audience:  []string{client.ClientId},
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        uuid.New().String(),
		},
		Type:   domain.TokenTypeAccess,
		Email:  user.Email,
		Name:   user.Name,
		Rights: user.Rights,
	}
	accessToken, err := s.Jwt.NewToken(accessClaims)
	if err != nil {
		return nil, err
	}

	scopeSet := make(map[string]bool, len(scope))
	for _, sc := range scope {
		scopeSet[sc] = true
	}

	idClaims := &domain.IDTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   strconv.Itoa(user.Id),
			Audience:  []string{client.ClientId},
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
		Nonce: nonce,
	}
	if scopeSet["email"] {
		idClaims.Email = user.Email
	}
	if scopeSet["profile"] {
		idClaims.Name = user.Name
	}
	idToken, err := s.Jwt.NewIDToken(idClaims)
	if err != nil {
		return nil, err
	}

	refreshId := uuid.New().String()
	refreshExpiry := now.Add(30 * 24 * time.Hour)
	refreshClaims := &domain.TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   strconv.Itoa(user.Id),
			Audience:  []string{client.ClientId},
			ExpiresAt: jwt.NewNumericDate(refreshExpiry),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        refreshId,
		},
		Type: domain.TokenTypeRefresh,
	}
	_, err = s.RefreshRepo.Create(ctx, &dto.RefreshTokenInput{
		Token:    refreshId,
		UserId:   user.Id,
		ClientId: client.Id,
		Scope:    scope,
		Expires:  refreshExpiry,
	})
	if err != nil {
		return nil, fmt.Errorf("create refresh token: %w", err)
	}
	refreshToken, err := s.Jwt.NewToken(refreshClaims)
	if err != nil {
		return nil, err
	}

	return &OIDCTokenResult{
		AccessToken:  accessToken,
		IDToken:      idToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int(accessTTL.Seconds()),
	}, nil
}
