package dto

import "oidc-server/internal/domain"

type RightInput struct {
	Type domain.RightType `json:"type"`
	Name string           `json:"name"`
}

type RightOutput struct {
	Id int `json:"id"`
	RightInput
}

type UserRightInput struct {
	Name  string
	Value any
}

type UserInput struct {
	Name     string
	Email    string
	Password string
}

type UserApiInput struct {
	UserInput
	Rights []UserRightInput
}

type UserDbInput struct {
	UserInput
	Rights []domain.Right
}
