package domain

import (
	"github.com/golang-jwt/jwt/v5"
)

type TokenType string

const (
	TokenTypeAccess  TokenType = "access"
	TokenTypeRefresh TokenType = "refresh"
)

type RefreshToken struct {
	Id        int         `db:"id" json:"id"`
	Token     string      `db:"token" json:"token"`
	UserId    int         `db:"user_id" json:"user_id"`
	ClientId  int         `db:"client_id" json:"client_id"`
	Scope     StringSlice `db:"scope" json:"scope"`
	Used      bool        `db:"used" json:"used"`
	Revoked   bool        `db:"revoked" json:"revoked"`
	CreatedAt SQLiteTime  `db:"created_at" json:"created_at"`
	ExpiresAt SQLiteTime  `db:"expires_at" json:"expires_at"`
}

type Token string

type TokenClaims struct {
	jwt.RegisteredClaims
	Type   TokenType `json:"type"`
	Email  string    `json:"email"`
	Name   string    `json:"name"`
	Rights []Right   `json:"rights"`
}

type IDTokenClaims struct {
	jwt.RegisteredClaims
	Nonce string `json:"nonce,omitempty"`
	Email string `json:"email,omitempty"`
	Name  string `json:"name,omitempty"`
}
