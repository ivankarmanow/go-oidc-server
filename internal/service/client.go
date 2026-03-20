package service

import (
	"context"
	"errors"
	"fmt"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"
	"oidc-server/internal/infra"
	"oidc-server/internal/port/repo"
)

type ClientService struct {
	Repo repo.ClientRepo
}

func (srv *ClientService) Ping() string {
	return "pong"
}

func (srv *ClientService) Create(ctx context.Context, clientIn dto.ClientInput) (*domain.Client, error) {
	clientSecret := infra.RandomHexString(16)

	id, err := srv.Repo.Create(ctx, clientIn, clientSecret)
	if err != nil {
		return nil, fmt.Errorf("create client: %w", err)
	}

	client, err := srv.Repo.GetById(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("fetch created client: %w", err)
	}

	return client, nil
}

func (srv *ClientService) GetById(ctx context.Context, id int) (*domain.Client, error) {
	client, err := srv.Repo.GetById(ctx, id)
	if errors.Is(err, domain.DBNotFoundError) {
		return nil, err
	} else if err != nil {
		return nil, fmt.Errorf("fetch client by id %d: %w", id, err)
	}
	return client, nil
}

func (srv *ClientService) GetByClientId(ctx context.Context, clientId string) (*domain.Client, error) {
	client, err := srv.Repo.GetByClientId(ctx, clientId)
	if errors.Is(err, domain.DBNotFoundError) {
		return nil, err
	} else if err != nil {
		return nil, fmt.Errorf("fetch client by client id %s: %w", clientId, err)
	}
	return client, nil
}

func (srv *ClientService) GetAll(ctx context.Context) ([]*domain.Client, error) {
	client, err := srv.Repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch all clients: %w", err)
	}
	return client, nil
}
