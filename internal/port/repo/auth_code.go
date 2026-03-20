package repo

import (
	"context"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"
)

type AuthCodeRepo interface {
	Create(ctx context.Context, input *dto.AuthCodeInput) (*domain.AuthCode, error)
	GetByCode(ctx context.Context, code string) (*domain.AuthCode, error)
	MarkUsed(ctx context.Context, id int) error
}
