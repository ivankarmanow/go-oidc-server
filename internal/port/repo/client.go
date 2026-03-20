package repo

import (
	"context"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"
)

type ClientRepo interface {
	Create(ctx context.Context, client dto.ClientInput, secret string) (int, error)
	GetById(ctx context.Context, id int) (*domain.Client, error)
	GetByClientId(ctx context.Context, clientId string) (*domain.Client, error)
	GetAll(ctx context.Context) ([]*domain.Client, error)
}
