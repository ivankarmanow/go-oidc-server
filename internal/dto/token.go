package dto

import (
	"oidc-server/internal/domain"
	"time"
)

type RefreshTokenInput struct {
	Token    string             `db:"token"`
	UserId   int                `db:"user_id"`
	ClientId int                `db:"client_id"`
	Scope    domain.StringSlice `db:"scope"`
	Expires  time.Time          `db:"expires_at"`
}

type AuthResult struct {
	AccessToken  domain.Token `json:"access_token"`
	RefreshToken domain.Token `json:"refresh_token"`
}
