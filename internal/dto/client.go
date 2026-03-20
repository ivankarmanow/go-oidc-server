package dto

import "oidc-server/internal/domain"

type ClientInput struct {
	Name         string
	ClientId     string             `json:"client_id"`
	RedirectUrls domain.StringSlice `json:"redirect_urls"`
	Scopes       domain.StringSlice
}
