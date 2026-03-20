package service

import (
	"context"
	"fmt"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"
	"oidc-server/internal/port/repo"
	"strconv"
	"strings"
)

type UserService struct {
	Repo repo.UserRepo
}

func toSliceStr(input any) (string, error) {
	raw, ok := input.([]any)
	if !ok {
		return "", domain.RightValueInvalid
	}
	res := make([]string, len(raw))
	for i, v := range raw {
		typed, ok := v.(string)
		if !ok {
			return "", domain.RightValueInvalid
		}
		res[i] = typed
	}
	return strings.Join(res, ";"), nil
}

func toSliceInt(input any) (string, error) {
	raw, ok := input.([]any)
	if !ok {
		return "", domain.RightValueInvalid
	}
	res := make([]string, len(raw))
	for i, v := range raw {
		if f, ok := v.(float64); ok {
			res[i] = strconv.Itoa(int(f))
		} else if val, ok := v.(int); ok {
			res[i] = strconv.Itoa(val)
		} else {
			return "", domain.RightValueInvalid
		}
	}
	return strings.Join(res, ";"), nil
}

func validateRightValue(Type domain.RightType, value any) (any, error) {
	switch Type {
	case domain.RightTypeString:
		if v, ok := value.(string); ok {
			return v, nil
		}
	case domain.RightTypeInt:
		if f, ok := value.(float64); ok {
			return int(f), nil
		}
		if i, ok := value.(int); ok {
			return i, nil
		}
	case domain.RightTypeBool:
		if v, ok := value.(bool); ok {
			return v, nil
		}
	case domain.RightTypeArrayString:
		return toSliceStr(value)
	case domain.RightTypeArrayInteger:
		return toSliceInt(value)
	default:
		return nil, domain.RightValueInvalid
	}
	return nil, domain.RightValueInvalid
}

func (s *UserService) Create(ctx context.Context, user *dto.UserApiInput) (*domain.User, error) {
	rights := make([]domain.Right, len(user.Rights))
	var val any
	for i, right := range user.Rights {
		rightDb, err := s.Repo.GetRightByName(ctx, right.Name)
		if err != nil {
			return nil, fmt.Errorf("no right with name %s: %w", right.Name, err)
		}
		if val, err = validateRightValue(rightDb.Type, right.Value); err != nil {
			return nil, fmt.Errorf("%w: expected %s, got %T", err, rightDb.Type, right.Value)
		}
		rights[i] = domain.Right{
			Id:    rightDb.Id,
			Name:  rightDb.Name,
			Type:  rightDb.Type,
			Value: val,
		}
	}
	userDb := dto.UserDbInput{
		UserInput: user.UserInput,
		Rights:    rights,
	}
	return s.Repo.Create(ctx, &userDb)
}

func (s *UserService) GetById(ctx context.Context, id int) (*domain.User, error) {
	user, err := s.Repo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := s.Repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) AllRights(ctx context.Context) ([]*dto.RightOutput, error) {
	rights, err := s.Repo.AllRights(ctx)
	if err != nil {
		return nil, err
	}
	return rights, nil
}
