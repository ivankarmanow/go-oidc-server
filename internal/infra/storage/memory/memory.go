package memory

import (
	"context"
	"oidc-server/internal/domain"
)

type ClientRepo struct{}

func (r ClientRepo) Create(ctx context.Context, client *domain.Client) (int, error) {
	return 1, nil
}

func (r ClientRepo) GetById(ctx context.Context, id int) (*domain.Client, error) {
	return nil, nil
}

func (r ClientRepo) GetByClientId(ctx context.Context, clientId string) (*domain.Client, error) {
	return nil, nil
}
