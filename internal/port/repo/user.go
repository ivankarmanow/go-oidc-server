package repo

import (
	"context"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"
)

type RightRepo interface {
	CreateRight(ctx context.Context, right *dto.RightInput) (*dto.RightOutput, error)
	AllRights(ctx context.Context) ([]*dto.RightOutput, error)
	GetRightById(ctx context.Context, id int) (*dto.RightOutput, error)
	GetRightByName(ctx context.Context, name string) (*dto.RightOutput, error)
}

type UserRepo interface {
	RightRepo
	Create(ctx context.Context, user *dto.UserDbInput) (*domain.User, error)
	GetById(ctx context.Context, id int) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
}
