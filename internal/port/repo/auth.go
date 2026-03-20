package repo

import (
	"context"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"
)

type RefreshTokenRepo interface {
	Create(ctx context.Context, tokenInput *dto.RefreshTokenInput) (*domain.RefreshToken, error)
	GetById(ctx context.Context, id int) (*domain.RefreshToken, error)
	GetByToken(ctx context.Context, token string) (*domain.RefreshToken, error)
	Expire(ctx context.Context, id int) error
}
