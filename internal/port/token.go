package port

import "oidc-server/internal/domain"

type TokenManager interface {
	NewToken(claims *domain.TokenClaims) (domain.Token, error)
	NewIDToken(claims *domain.IDTokenClaims) (domain.Token, error)
	Parse(token domain.Token) (*domain.TokenClaims, error)
}
