package infra

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"oidc-server/internal/domain"

	"github.com/golang-jwt/jwt/v5"
)

type JwtManager struct {
	privateKey *rsa.PrivateKey
}

func NewJwtManager(privateKey *rsa.PrivateKey) *JwtManager {
	return &JwtManager{privateKey: privateKey}
}

func (j *JwtManager) PublicKey() *rsa.PublicKey {
	return &j.privateKey.PublicKey
}

func (j *JwtManager) NewIDToken(claims *domain.IDTokenClaims) (domain.Token, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := token.SignedString(j.privateKey)
	if err != nil {
		return "", fmt.Errorf("sign id token: %w", err)
	}
	return domain.Token(signed), nil
}

func (j *JwtManager) NewToken(claims *domain.TokenClaims) (domain.Token, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, *claims)
	signed, err := token.SignedString(j.privateKey)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return domain.Token(signed), nil
}

func (j *JwtManager) Parse(token domain.Token) (*domain.TokenClaims, error) {
	parsed, err := jwt.ParseWithClaims(string(token), &domain.TokenClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return &j.privateKey.PublicKey, nil
	})
	if err != nil {
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return nil, domain.TokenExpiredError
		case errors.Is(err, jwt.ErrTokenSignatureInvalid):
			return nil, domain.InvalidTokenError
		case errors.Is(err, jwt.ErrTokenMalformed):
			return nil, domain.InvalidTokenError
		default:
			return nil, fmt.Errorf("parse token: %w", err)
		}
	}

	claims, ok := parsed.Claims.(*domain.TokenClaims)
	if !ok || !parsed.Valid {
		return nil, domain.InvalidTokenError
	}

	return claims, nil
}
